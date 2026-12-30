package pool

import (
	"smitten/internal/review"
	"smitten/internal/settings"
)

// WeightOf is how large a model a reviewer needs, and where that was set: reviewer (its own file, or the built-in
// that file extends), manuscript, doc, workspace, user, or default when nobody set it.
func WeightOf(res *settings.Resolved, name string, r *Reviewer) (value, from string) {
	return setBy(res, name, r.Weight, review.Standard, func(l *settings.Layer) *string { return l.ReviewerWeightDefault })
}

// DispositionOf is the temper a reviewer reads in, and where that was set: command when the command names one,
// else as WeightOf.
func DispositionOf(res *settings.Resolved, name string, r *Reviewer, command string) (value, from string) {
	if command != "" {
		return command, "command"
	}
	return setBy(res, name, r.Disposition, review.Fair, func(l *settings.Layer) *string { return l.ReviewerDispositionDefault })
}

// setBy takes the first that is set: the file, then the settings, the closest first. The settings do not reach a
// gate, which reads after every change.
func setBy(res *settings.Resolved, name, file, fallback string, setting func(*settings.Layer) *string) (value, from string) {
	if file != "" {
		return file, "reviewer"
	}
	if l := res.Layers; !IsGate(name) {
		for _, f := range []struct {
			layer *settings.Layer
			from  string
		}{{l.Manuscript, "manuscript"}, {l.Doc, "doc"}, {l.Workspace, "workspace"}, {l.User, "user"}} {
			if f.layer == nil {
				continue
			}
			if p := setting(f.layer); p != nil && *p != "" {
				return *p, f.from
			}
		}
	}
	return fallback, "default"
}
