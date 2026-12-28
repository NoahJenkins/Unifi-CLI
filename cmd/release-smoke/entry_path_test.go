package main

import "testing"

func TestCleanEntryPathAcceptsOnlyPlainPathsUnderTheRoot(t *testing.T) {
	for name, want := range map[string]string{
		"root":          "",
		"root/":         "",
		"root/dir/file": "",
		"":              `unsafe source entry ""`,
		"/root/file":    `unsafe source entry "/root/file"`,
		`root\file`:     `unsafe source entry "root\\file"`,
		"root/../file":  `unsafe source entry "root/../file"`,
		"root//file":    `unsafe source entry "root//file"`,
		"./root/file":   `unsafe source entry "./root/file"`,
		"..":            `unsafe source entry ".."`,
		"../root/file":  `unsafe source entry "../root/file"`,
		"other/file":    `source entry "other/file" is outside root "root"`,
		"rootless/file": `source entry "rootless/file" is outside root "root"`,
	} {
		_, err := cleanEntryPath("source", name, "root")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("cleanEntryPath(%q) error = %q, want %q", name, got, want)
		}
	}
	if _, err := validateArchiveEntry("root/dir/", "root", true); err == nil {
		t.Error("validateArchiveEntry accepted a nested directory")
	}
}
