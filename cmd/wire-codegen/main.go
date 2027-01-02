// Command wire-codegen writes the API's OpenAPI document and its reference pages from
// the table that serves the calls. Run it from the module root.
package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/cplieger/access/accesshttp"
	"github.com/cplieger/access/accesswire"
	"github.com/cplieger/go/core/errcode"
	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/httpwire"
	"github.com/cplieger/go/storewire/backupapi"
	"github.com/cplieger/go/storewire/settingsapi"
	"github.com/cplieger/go/wiregen/v3"
	"go.escarcelle.dev/trouvere/internal/accounts"
	"go.escarcelle.dev/trouvere/internal/clientaddr"
	"go.escarcelle.dev/trouvere/internal/embedded"
	"go.escarcelle.dev/trouvere/internal/language"
	"go.escarcelle.dev/trouvere/internal/media"
	"go.escarcelle.dev/trouvere/internal/mediasource"
	"go.escarcelle.dev/trouvere/internal/mediawrite"
	"go.escarcelle.dev/trouvere/internal/provider"
	"go.escarcelle.dev/trouvere/internal/rank"
	"go.escarcelle.dev/trouvere/internal/search"
	"go.escarcelle.dev/trouvere/internal/settings"
	"go.escarcelle.dev/trouvere/internal/statedb"
	"go.escarcelle.dev/trouvere/internal/status"
	"go.escarcelle.dev/trouvere/internal/timing"
	"go.escarcelle.dev/trouvere/internal/tmdbcatalogue"
	"go.escarcelle.dev/trouvere/internal/wirespec"
	"go.escarcelle.dev/trouvere/internal/wirespec/accountcalls"
)

func main() {
	if err := generate(context.Background(), "."); err != nil {
		fmt.Fprintln(os.Stderr, "wire-codegen:", err)
		os.Exit(1)
	}
}

func generate(ctx context.Context, root string) error {
	calls, stop, err := accountcalls.Table(ctx)
	if err != nil {
		return err
	}
	defer stop()
	all, err := derive(calls)
	if err != nil {
		return err
	}
	calls.Adapters = slices.DeleteFunc(calls.Adapters, func(u httpwire.AdapterUse) bool { return u.Admits })
	own, err := derive(calls)
	if err != nil {
		return err
	}
	spare, err := os.MkdirTemp("", "wire-codegen")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(spare) }()
	r := registry()
	r.Table = all
	r.TSNames[wiregen.TypeRef[accesshttp.Readiness]()] = "SingleSignOnReadiness"
	err = r.Generate(ctx, wiregen.WithOpenAPIFiles(root+"/docs/openapi.json"),
		wiregen.WithReferenceFiles(root+"/docs/api-reference.html", spare+"/all.md"), wiregen.WithRequireJSONTags(true))
	if err != nil {
		return err
	}
	// GitHub shows a Markdown page over 512 KB as plain text, so its page has trouvere's own calls.
	delete(r.TSNames, wiregen.TypeRef[accesshttp.Readiness]())
	r.Table, r.OpenAPI.Description = own, "The calls for signing in, for people and for API keys begin with /api/auth. They are in docs/openapi.json, and on the page that trouvere itself serves at /api/reference."
	return r.Generate(ctx, wiregen.WithOpenAPIFiles(spare+"/own.json"), wiregen.WithReferenceFiles(spare+"/own.html", root+"/docs/api-reference.md"), wiregen.WithRequireJSONTags(true))
}

func derive(t *httpwire.Table) (*httpwire.Table, error) {
	return httpwire.Derive(t, func(httpwire.Access) []errcode.Code { return nil })
}

func registry() wiregen.Registry {
	return wiregen.Registry{
		OpenAPI: wiregen.OpenAPIInfo{Title: "trouvere"},
		Enums: []wiregen.EnumRef{
			wiregen.StringEnum[accesswire.LogOrder](),
			wiregen.StringEnum[status.ConditionCode](), wiregen.StringEnum[health.Level](), wiregen.StringEnum[health.FactKind](),
			wiregen.TextEnum[clientaddr.Reason](), wiregen.TextEnum[statedb.Coverage](), wiregen.TextEnum[statedb.Standing](), wiregen.TextEnum[statedb.TryResult](),
			wiregen.TextEnum[language.Class](), wiregen.TextEnum[language.Closeness](), wiregen.TextEnum[language.Variant](),
			wiregen.TextEnum[media.Kind](), wiregen.TextEnum[media.Scheme](), wiregen.TextEnum[mediasource.Reason](), wiregen.TextEnum[mediawrite.FolderState](),
			wiregen.TextEnum[rank.Fit](), wiregen.TextEnum[rank.MatchedBy](), wiregen.TextEnum[rank.Tri](),
			wiregen.TextEnum[search.Answer](), wiregen.TextEnum[search.AskState](), wiregen.TextEnum[search.WhyNot](),
			wiregen.TextEnum[status.Health](), wiregen.TextEnum[status.Kind](), wiregen.TextEnum[status.Outcome](), wiregen.TextEnum[status.State](),
			wiregen.TextEnum[timing.Action](), wiregen.TextEnum[timing.Method](), wiregen.TextEnum[timing.SkipReason](), wiregen.TextEnum[timing.Verdict](),
			wiregen.TextEnum[wirespec.Readiness](), wiregen.TextEnum[wirespec.SyncMethod](), wiregen.TextEnum[wirespec.Unread](), wiregen.TextEnum[language.WantedBy](), wiregen.StringEnum[wirespec.TimingKind](),
			wiregen.StringEnum[wirespec.AttemptRefusal](), wiregen.StringEnum[settings.LogLevel](), wiregen.StringEnum[settings.LogFormat](), wiregen.StringEnum[wirespec.KeyState](), wiregen.StringEnum[wirespec.RootSort](), wiregen.StringEnum[wirespec.SiteLogin](), wiregen.StringEnum[settingsapi.SecretState](), wiregen.StringEnum[settingsapi.Effect](), wiregen.StringEnum[wirespec.ServerType](), wiregen.StringEnum[wirespec.SourceType](), wiregen.StringEnum[wirespec.TestReason](),
			wiregen.StringEnum[backupapi.Condition](), wiregen.StringEnum[backupapi.Outcome](), wiregen.StringEnum[backupapi.Refused](), wiregen.StringEnum[backupapi.Replacer](), wiregen.StringEnum[backupapi.Trouble](), wiregen.StringEnum[backupapi.Why](),
		},
		TSNames: map[wiregen.Type]string{
			wiregen.TypeRef[backupapi.Settings]():           "BackupSettings",
			wiregen.TypeRef[backupapi.Asked]():              "BackupAsked",
			wiregen.TypeRef[backupapi.Attempt]():            "BackupAttempt",
			wiregen.TypeRef[backupapi.Back]():               "BackupBack",
			wiregen.TypeRef[backupapi.Change]():             "BackupChange",
			wiregen.TypeRef[backupapi.Condition]():          "BackupCondition",
			wiregen.TypeRef[backupapi.File]():               "BackupFile",
			wiregen.TypeRef[backupapi.Folder]():             "BackupFolder",
			wiregen.TypeRef[backupapi.Folders]():            "BackupFolders",
			wiregen.TypeRef[backupapi.Move]():               "BackupMove",
			wiregen.TypeRef[backupapi.Outcome]():            "BackupOutcome",
			wiregen.TypeRef[backupapi.Past]():               "BackupPast",
			wiregen.TypeRef[backupapi.Refused]():            "BackupRefused",
			wiregen.TypeRef[backupapi.Replaced]():           "BackupReplaced",
			wiregen.TypeRef[backupapi.Replacer]():           "BackupReplacer",
			wiregen.TypeRef[backupapi.Restore]():            "BackupRestore",
			wiregen.TypeRef[backupapi.Run]():                "BackupRun",
			wiregen.TypeRef[backupapi.Runs]():               "BackupRuns",
			wiregen.TypeRef[backupapi.State]():              "BackupState",
			wiregen.TypeRef[backupapi.Trouble]():            "BackupTrouble",
			wiregen.TypeRef[backupapi.Why]():                "BackupWhy",
			wiregen.TypeRef[embedded.Config]():              "EmbeddedSettings",
			wiregen.TypeRef[wirespec.Condition]():           "Condition",
			wiregen.TypeRef[language.Settings]():            "LanguageSettings",
			wiregen.TypeRef[mediasource.ScheduleSettings](): "ScanSettings",
			wiregen.TypeRef[search.Config]():                "SearchSettings",
			wiregen.TypeRef[settings.Log]():                 "LogSettings",
			wiregen.TypeRef[timing.CleanOptions]():          "CleanUpSettings",
			wiregen.TypeRef[timing.Config]():                "TimingSettings",
			wiregen.TypeRef[tmdbcatalogue.Metadata]():       "MetadataSettings",
			wiregen.TypeRef[accounts.Reach]():               "ReachSettings",
			wiregen.TypeRef[accounts.SignIn]():              "SignInSettings",
			wiregen.TypeRef[accounts.SingleSignOn]():        "SingleSignOnSettings",
			wiregen.TypeRef[provider.Site]():                "SiteSettings",
			wiregen.TypeRef[media.Kind]():                   "MediaKind",
			wiregen.TypeRef[mediasource.Reason]():           "UnidentifiedReason",
			wiregen.TypeRef[media.Scheme]():                 "NumberingScheme",
			wiregen.TypeRef[status.Kind]():                  "JobKind",
			wiregen.TypeRef[status.State]():                 "JobState",
			wiregen.TypeRef[status.Outcome]():               "JobOutcome",
			wiregen.TypeRef[status.Health]():                "ProviderHealth",
			wiregen.TypeRef[language.Class]():               "LanguageClass",
			wiregen.TypeRef[language.Closeness]():           "LanguageCloseness",
			wiregen.TypeRef[language.Variant]():             "SubtitleVariant",
			wiregen.TypeRef[clientaddr.Reason]():            "ExposureReason",
			wiregen.TypeRef[search.Answer]():                "ProviderAnswer",
			wiregen.TypeRef[rank.Tri]():                     "Agreement",
			wiregen.TypeRef[timing.Action]():                "TimingAction",
			wiregen.TypeRef[timing.Method]():                "TimingMethod",
			wiregen.TypeRef[timing.SkipReason]():            "TimingSkip",
			wiregen.TypeRef[timing.Verdict]():               "TimingVerdict",
		},
		Unions: []wiregen.Union{timingUnion()},
	}
}

// timingUnion is wirespec.TimingWire, whose every kind sends all its members.
func timingUnion() wiregen.Union {
	const scale = "scale"
	members := map[string][]string{
		"identity": {}, "shift": {"ms"}, "linear": {scale, "offset_ms"}, "piecewise": {scale, "segments"},
	}
	required := maps.Clone(members)
	delete(required, "identity")
	return wiregen.Union{Type: wiregen.TypeRef[wirespec.TimingWire](), Tag: "kind", Cases: members, Required: required}
}
