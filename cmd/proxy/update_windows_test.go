//go:build windows

package main

import (
	"errors"
	"io"
	"log"
	"slices"
	"testing"
)

func TestWindowsUpdateRestoresPreviousVersionWhenInstallOrStartupFails(t *testing.T) {
	const oldVersion = "0.0.32"
	const newVersion = "0.0.33"
	for _, tc := range []struct {
		name        string
		setupFails  bool
		reopenFails bool
		rollbackOK  bool
		want        []string
		ok          bool
	}{
		{name: "success", want: []string{"setup " + newVersion, "open update_done " + newVersion}, ok: true},
		{name: "setup failure", setupFails: true, rollbackOK: true, want: []string{"setup " + newVersion, "setup " + oldVersion, "open update_restored " + oldVersion}, ok: true},
		{name: "startup failure", reopenFails: true, rollbackOK: true, want: []string{"setup " + newVersion, "open update_done " + newVersion, "setup " + oldVersion, "open update_restored " + oldVersion}, ok: true},
		{name: "unrecoverable", setupFails: true, want: []string{"setup " + newVersion, "setup " + oldVersion, "open update_restored " + oldVersion}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var steps []string
			installed := oldVersion
			install := func(version string) error {
				steps = append(steps, "setup "+version)
				if (version == newVersion && tc.setupFails) || (version == oldVersion && !tc.rollbackOK) {
					return errors.New("installer exited with an error")
				}
				installed = version
				return nil
			}
			reopen := func(version, status string) bool {
				steps = append(steps, "open "+status+" "+version)
				if installed != version {
					t.Fatalf("reopened %s while %s is installed", version, installed)
				}
				if version == newVersion {
					return !tc.reopenFails
				}
				return tc.rollbackOK
			}
			ok := installAndRecover(oldVersion, newVersion, install, reopen, log.New(io.Discard, "", 0))
			if ok != tc.ok || !slices.Equal(steps, tc.want) {
				t.Fatalf("result=%t, actions=%q; want result=%t, actions=%q", ok, steps, tc.ok, tc.want)
			}
		})
	}
}
