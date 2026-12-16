package archive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"sessionbridge/internal/progress"
)

// PruneResult summarizes an archive cleaning run.
type PruneResult struct {
	BeforeSessions  int       `json:"before_sessions"`
	AfterSessions   int       `json:"after_sessions"`
	RemovedSessions int       `json:"removed_sessions"`
	BeforeBytes     int64     `json:"before_bytes"`
	AfterBytes      int64     `json:"after_bytes"`
	Manifest        *Manifest `json:"manifest"`
}

// Prune removes sessions whose keys are in removeKeys from srcPath, dropping any archived
// files exclusively owned by those sessions, atomically rewriting srcPath and its sidecar,
// and verifying the resulting archive.
func Prune(srcPath, tempDir string, removeKeys map[string]bool, prog progress.Func) (*PruneResult, error) {
	if len(removeKeys) == 0 {
		return nil, errors.New("select at least one session to remove")
	}
	st, err := os.Stat(srcPath)
	if err != nil {
		return nil, err
	}
	beforeBytes := st.Size()

	m, err := ReadManifest(srcPath)
	if err != nil {
		return nil, err
	}
	if len(m.Sessions) == 0 {
		return nil, errors.New("this archive has no selectable sessions to clean")
	}

	var keptSessions []SessionEntry
	var removedSessions []SessionEntry
	for _, se := range m.Sessions {
		if removeKeys[se.Key] {
			removedSessions = append(removedSessions, se)
		} else {
			keptSessions = append(keptSessions, se)
		}
	}
	if len(removedSessions) == 0 {
		return nil, errors.New("none of the selected sessions were found in this archive")
	}
	if len(keptSessions) == 0 {
		return nil, errors.New("cannot remove every session from an archive; delete the archive instead")
	}

	keptFileSet := make(map[string]bool)
	keptProfilesSet := make(map[string]bool)
	for _, se := range keptSessions {
		keptProfilesSet[se.Profile] = true
		for _, fp := range se.Files {
			keptFileSet[fp] = true
		}
	}

	removedFileSet := make(map[string]bool)
	for _, se := range removedSessions {
		for _, fp := range se.Files {
			if !keptFileSet[fp] {
				removedFileSet[fp] = true
			}
		}
	}

	var keptFiles []FileEntry
	keptFileMap := make(map[string]bool)
	for _, fe := range m.Files {
		if removedFileSet[fe.Path] {
			continue
		}
		keptFiles = append(keptFiles, fe)
		keptFileMap[fe.Path] = true
		if prof, _, _ := fe.Split(); prof != "" {
			keptProfilesSet[prof] = true
		}
	}
	if len(keptFiles) == 0 {
		return nil, errors.New("no files remain after removing selected sessions")
	}

	var keptProfiles []ProfileEntry
	sessionCountByProf := make(map[string]int, len(keptProfilesSet))
	for _, se := range keptSessions {
		sessionCountByProf[se.Profile]++
	}
	for _, pe := range m.Profiles {
		if !keptProfilesSet[pe.Name] {
			continue
		}
		if pe.Counts != nil {
			cloned := make(map[string]int, len(pe.Counts))
			for k, v := range pe.Counts {
				cloned[k] = v
			}
			if _, ok := cloned["sessions"]; ok || m.Partial {
				cloned["sessions"] = sessionCountByProf[pe.Name]
			}
			pe.Counts = cloned
		}
		keptProfiles = append(keptProfiles, pe)
	}

	stageBase := tempDir
	if stageBase != "" {
		if err := os.MkdirAll(stageBase, 0o700); err != nil {
			return nil, fmt.Errorf("create staging dir: %w", err)
		}
	}
	stageDir, err := os.MkdirTemp(stageBase, "sessionbridge-prune-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(stageDir)

	if _, err := ExtractWithProgress(srcPath, stageDir, func(fe FileEntry) bool {
		return keptFileMap[fe.Path]
	}, prog); err != nil {
		return nil, err
	}

	cleaned := *m
	cleaned.Partial = true
	cleaned.Profiles = keptProfiles
	cleaned.Sessions = keptSessions
	cleaned.Files = keptFiles

	if err := WriteWithProgress(srcPath, stageDir, &cleaned, prog); err != nil {
		return nil, err
	}
	verified, err := VerifyWithProgress(srcPath, prog)
	if err != nil {
		return nil, fmt.Errorf("post-clean verification failed: %w", err)
	}
	afterSt, err := os.Stat(srcPath)
	var afterBytes int64
	if err == nil && afterSt != nil {
		afterBytes = afterSt.Size()
	}

	return &PruneResult{
		BeforeSessions:  len(m.Sessions),
		AfterSessions:   len(keptSessions),
		RemovedSessions: len(removedSessions),
		BeforeBytes:     beforeBytes,
		AfterBytes:      afterBytes,
		Manifest:        verified,
	}, nil
}

// TempDirForArchive returns a safe staging parent beside archPath when tempDir is empty.
func TempDirForArchive(archPath, tempDir string) string {
	if tempDir != "" {
		return tempDir
	}
	return filepath.Dir(archPath)
}
