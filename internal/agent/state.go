package agent

import (
	"errors"
	"fmt"
	"os"

	"exitnode/internal/limits"
)

// #GPT: At startup migrate only a missing state file and commit before deleting the original.
func (a *Agent) loadLimits(legacy string) error {
	if a.limPath == "" {
		return nil
	}
	st, err := limits.Load(a.limPath)
	migrate := errors.Is(err, os.ErrNotExist) && !a.cfg.LANOnly && legacy != "" && legacy != a.limPath
	if migrate {
		st, err = limits.Load(legacy)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	a.keys, a.defaultLimits = st.Keys, st.Values
	for i := range a.keys {
		if migrate && isZeroValues(a.keys[i].Limits) {
			a.keys[i].Limits = st.Values
		}
		a.rollKeyLocked(&a.keys[i])
	}
	if !migrate {
		return nil
	}
	if err := limits.Save(a.limPath, st); err != nil {
		return fmt.Errorf("migrate agent state: %w", err)
	}
	a.limDirty = false
	if err := os.Remove(legacy); err != nil {
		a.log.Printf("remove previous agent state: %v", err)
	}
	return nil
}
