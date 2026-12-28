package domain

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/noahjenkins/unifi-cli/internal/apperr"
	"github.com/noahjenkins/unifi-cli/internal/client"
	"github.com/noahjenkins/unifi-cli/internal/resolve"
)

// wireDocumentsEqual compares JSON-shaped controller documents after a JSON
// round trip so integer inputs and decoded JSON numbers have the same meaning.
func wireDocumentsEqual(a, b any) bool {
	return wireDocumentsEqualAtPaths(a, b, nil)
}

func wireDocumentsEqualAtPaths(a, b any, setPaths map[string]struct{}) bool {
	left, leftOK := normalizeWireDocument(a, "", setPaths)
	right, rightOK := normalizeWireDocument(b, "", setPaths)
	return leftOK && rightOK && reflect.DeepEqual(left, right)
}

func wireDocumentContains(observed, requested any, setPaths map[string]struct{}) bool {
	actual, actualOK := normalizeWireDocument(observed, "", setPaths)
	want, wantOK := normalizeWireDocument(requested, "", setPaths)
	return actualOK && wantOK && wireValueContains(actual, want)
}

func normalizeWireDocument(value any, path string, setPaths map[string]struct{}) (any, bool) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, false
	}
	var normalized any
	if err := json.Unmarshal(encoded, &normalized); err != nil {
		return nil, false
	}
	return normalizeWireValue(normalized, path, setPaths), true
}

func normalizeWireValue(value any, path string, setPaths map[string]struct{}) any {
	switch typed := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			out[key] = normalizeWireValue(item, childPath, setPaths)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		childPath := "*"
		if path != "" {
			childPath = path + ".*"
		}
		for i, item := range typed {
			out[i] = normalizeWireValue(item, childPath, setPaths)
		}
		if _, isSet := setPaths[path]; isSet {
			sort.Slice(out, func(i, j int) bool {
				left, _ := json.Marshal(out[i])
				right, _ := json.Marshal(out[j])
				return string(left) < string(right)
			})
		}
		return out
	default:
		return typed
	}
}

func wireValueContains(observed, requested any) bool {
	switch want := requested.(type) {
	case map[string]any:
		actual, ok := observed.(map[string]any)
		if !ok {
			return false
		}
		for key, expectedValue := range want {
			actualValue, exists := actual[key]
			if !exists || !wireValueContains(actualValue, expectedValue) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(observed, requested)
	}
}

type officialCollectionAPI interface {
	FetchOfficialObjects(context.Context, string) ([]map[string]any, error)
}

type officialSiteCollectionAPI interface {
	officialCollectionAPI
	IntegrationSitePath(context.Context, ...string) (string, error)
}

type officialDetailAPI interface {
	DoOfficial(context.Context, string, string, any, any) error
}

type officialSizedDetailAPI interface {
	DoOfficialSized(context.Context, string, string, any, any) (int, error)
}

type officialMutationAPI interface {
	officialSiteCollectionAPI
	officialDetailAPI
}

const (
	officialDetailConcurrencyLimit = client.MaxConcurrentRequests
	officialDetailRequestLimit     = 1000
	officialDetailByteLimit        = 32 << 20
	officialDetailOperationTimeout = 2 * time.Minute
)

func officialOperationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, officialDetailOperationTimeout)
}

func fetchOfficialGlobal(api any, ctx context.Context, parts ...string) ([]map[string]any, error) {
	fetcher, ok := api.(officialCollectionAPI)
	if !ok {
		return nil, errOfficialCollectionUnavailable()
	}
	return fetcher.FetchOfficialObjects(ctx, client.OfficialPath(parts...))
}

func fetchOfficialSite(api any, ctx context.Context, parts ...string) ([]map[string]any, error) {
	fetcher, ok := api.(officialSiteCollectionAPI)
	if !ok {
		return nil, errOfficialCollectionUnavailable()
	}
	path, err := fetcher.IntegrationSitePath(ctx, parts...)
	if err != nil {
		return nil, err
	}
	return fetcher.FetchOfficialObjects(ctx, path)
}

// listOfficialByName lists a site collection, ordered by name and then ID.
func listOfficialByName[T resolve.Identifiable](ctx context.Context, api any, normalize func(map[string]any) T, parts ...string) ([]T, error) {
	raw, err := fetchOfficialSite(api, ctx, parts...)
	if err != nil {
		return nil, err
	}
	items := make([]T, 0, len(raw))
	for _, item := range raw {
		items = append(items, normalize(item))
	}
	slices.SortStableFunc(items, func(a, b T) int {
		return cmp.Or(cmp.Compare(a.GetName(), b.GetName()), cmp.Compare(a.GetID(), b.GetID()))
	})
	return items, nil
}

// getOfficialDetail reads the full document of the one item that matches query.
func getOfficialDetail[T resolve.Identifiable](ctx context.Context, api any, items []T, normalize func(map[string]any) T, query string, parts ...string) (T, error) {
	var zero T
	item, err := resolve.One(items, query)
	if err != nil {
		return zero, err
	}
	raw, err := fetchOfficialSiteDetail(api, ctx, item.GetID(), parts...)
	if err != nil {
		return zero, err
	}
	return normalize(raw), nil
}

// resolveOfficialDocument finds the one mutation target that matches query and
// returns it with a copy of its complete document.
func resolveOfficialDocument[T resolve.Identifiable](ctx context.Context, api any, normalize func(map[string]any) T, query, label string, parts ...string) (T, map[string]any, error) {
	var zero T
	items, err := listOfficialByName(ctx, api, normalize, parts...)
	if err != nil {
		return zero, nil, err
	}
	selected, err := resolve.One(items, query)
	if err != nil {
		return zero, nil, err
	}
	if !looksLikeUUID(selected.GetID()) {
		return zero, nil, apperr.Newf(apperr.Conflict, "official %s target has an invalid ID", label)
	}
	wire, err := fetchOfficialSiteDetail(api, ctx, selected.GetID(), parts...)
	if err != nil {
		return zero, nil, err
	}
	return normalize(wire), deepCloneMap(wire), nil
}

func errOfficialCollectionUnavailable() error {
	return apperr.New(apperr.Internal, "official collection transport is unavailable")
}

func fetchOfficialSiteDetail(api any, ctx context.Context, id string, parts ...string) (map[string]any, error) {
	item, _, err := fetchOfficialSiteDetailSized(api, ctx, id, parts...)
	return item, err
}

func fetchOfficialSiteDetailSized(api any, ctx context.Context, id string, parts ...string) (map[string]any, int, error) {
	fetcher, collectionOK := api.(officialSiteCollectionAPI)
	detailer, detailOK := api.(officialDetailAPI)
	if !collectionOK || !detailOK {
		return nil, 0, apperr.New(apperr.Internal, "official resource detail transport is unavailable")
	}
	pathParts := append(append([]string(nil), parts...), id)
	path, err := fetcher.IntegrationSitePath(ctx, pathParts...)
	if err != nil {
		return nil, 0, err
	}
	var item map[string]any
	responseBytes := 0
	if sized, ok := api.(officialSizedDetailAPI); ok {
		responseBytes, err = sized.DoOfficialSized(ctx, http.MethodGet, path, nil, &item)
	} else {
		err = detailer.DoOfficial(ctx, http.MethodGet, path, nil, &item)
		if err == nil {
			encoded, encodeErr := json.Marshal(item)
			if encodeErr != nil {
				return nil, 0, apperr.Newf(apperr.Internal, "encode official detail size: %v", encodeErr)
			}
			responseBytes = len(encoded)
		}
	}
	if err != nil {
		return nil, 0, err
	}
	if strField(item, "id") != id {
		return nil, 0, apperr.New(apperr.Internal, "official resource detail ID does not match requested resource")
	}
	return item, responseBytes, nil
}

func fetchOfficialSiteDetails(ctx context.Context, api any, overviews []map[string]any, parts ...string) ([]map[string]any, error) {
	if len(overviews) == 0 {
		return []map[string]any{}, nil
	}
	if len(overviews) > officialDetailRequestLimit {
		return nil, apperr.Newf(apperr.Internal, "official detail request count %d exceeds maximum of %d", len(overviews), officialDetailRequestLimit)
	}
	for _, overview := range overviews {
		if strField(overview, "id") == "" {
			return nil, apperr.New(apperr.Internal, "official resource overview is missing an ID")
		}
	}

	type detailJob struct {
		index int
		id    string
	}
	// The official API exposes several stable fields only on detail routes.
	// Keep fan-out small and fixed; one failed detail cancels the batch and the
	// caller receives no partial result.
	workerCount := officialDetailConcurrencyLimit
	if len(overviews) < workerCount {
		workerCount = len(overviews)
	}
	operationCtx, operationCancel := context.WithTimeout(ctx, officialDetailOperationTimeout)
	defer operationCancel()
	workCtx, cancel := context.WithCancel(operationCtx)
	defer cancel()
	jobs := make(chan detailJob)
	results := make([]map[string]any, len(overviews))
	var workers sync.WaitGroup
	var firstErr error
	var errOnce sync.Once
	var budgetMu sync.Mutex
	aggregateBytes := 0

	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for {
				select {
				case <-workCtx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					detail, responseBytes, err := fetchOfficialSiteDetailSized(api, workCtx, job.id, parts...)
					if err != nil {
						errOnce.Do(func() {
							firstErr = err
							cancel()
						})
						return
					}
					budgetMu.Lock()
					if responseBytes < 0 || aggregateBytes > officialDetailByteLimit-responseBytes {
						budgetMu.Unlock()
						errOnce.Do(func() {
							firstErr = apperr.Newf(apperr.Internal, "official detail aggregate bytes exceed maximum of %d", officialDetailByteLimit)
							cancel()
						})
						return
					}
					aggregateBytes += responseBytes
					budgetMu.Unlock()
					results[job.index] = detail
				}
			}
		}()
	}

sendJobs:
	for index, overview := range overviews {
		job := detailJob{index: index, id: strField(overview, "id")}
		select {
		case <-workCtx.Done():
			break sendJobs
		case jobs <- job:
		}
	}
	close(jobs)
	workers.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := operationCtx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func requireOfficialMutationAPI(api any) (officialMutationAPI, error) {
	transport, ok := api.(officialMutationAPI)
	if !ok {
		return nil, apperr.New(apperr.Internal, "official mutation transport is unavailable")
	}
	return transport, nil
}

func requireObservedResourceID(observed map[string]any, expectedID, resource string) error {
	if strField(observed, "id") != expectedID {
		return apperr.Newf(apperr.Conflict, "%s verification failed: observed ID does not match expected target", resource)
	}
	return nil
}

func deepCloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = deepCloneValue(value)
	}
	return out
}

func deepCloneValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return deepCloneMap(typed)
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = deepCloneValue(item)
		}
		return out
	case []string:
		return append([]string(nil), typed...)
	default:
		return typed
	}
}

// resolveLegacyMutationTarget maps an official UUID to the one legacy object
// with the same identity. Callers first handle exact legacy IDs and queries
// that are not UUIDs.
func resolveLegacyMutationTarget[T resolve.Identifiable](legacy, official []T, query, resource string, sameIdentity func(T, T) bool) (T, error) {
	var zero T
	officialTarget, ok := findExactID(official, query)
	if !ok {
		return resolve.One(legacy, query)
	}

	matches := make([]T, 0, 1)
	for _, item := range legacy {
		if sameIdentity(officialTarget, item) {
			matches = append(matches, item)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return zero, apperr.Newf(apperr.NotFound, "official %s %q has no matching legacy object", resource, query)
	default:
		return zero, apperr.Newf(apperr.AmbiguousID, "official %s %q matches multiple legacy objects", resource, query)
	}
}

func findExactID[T resolve.Identifiable](items []T, id string) (T, bool) {
	var zero T
	for _, item := range items {
		if item.GetID() == id {
			return item, true
		}
	}
	return zero, false
}

func sameMAC(a, b resolve.Identifiable) bool {
	return a.GetMAC() != "" && b.GetMAC() != "" && resolve.NormalizeMAC(a.GetMAC()) == resolve.NormalizeMAC(b.GetMAC())
}

func sameName(a, b resolve.Identifiable) bool {
	return a.GetName() != "" && a.GetName() == b.GetName()
}

func looksLikeUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, r := range strings.ToLower(value) {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
				return false
			}
		}
	}
	return true
}
