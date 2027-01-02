package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/cplieger/go/apptest/alertrules"
	"github.com/cplieger/go/health/v2"
	"github.com/cplieger/go/measure/v3"
	"github.com/cplieger/go/sqlitestore"
	"github.com/cplieger/go/sqlitestore/backup"
	"go.escarcelle.dev/trouvere/internal/mediasource"
	"go.escarcelle.dev/trouvere/internal/obs"
	"go.escarcelle.dev/trouvere/internal/scan"
	"go.escarcelle.dev/trouvere/internal/status"
	"go.escarcelle.dev/trouvere/internal/status/statustest"
)

// TestAlertRules holds alerts/promql.yaml to the registry serve builds, a
// Scanner's series registered as serve registers them. Released
// makes dropping or renaming a shipped rule a decision written here.
func TestAlertRules(t *testing.T) {
	st, err := status.New(t.Context(), statustest.NewMemPersister())
	if err != nil {
		t.Fatal(err)
	}
	st.Configure(status.SubjectProvider, []string{"a", "b"})
	var reason health.Facts
	reason.SetText(status.FactReason, status.ReasonDNS)
	st.Report(status.CodeProvider, "a", true, reason)
	st.Report(status.CodeAdminSocket, "", true, nil)

	const stale = "TrouvereBackupStale reads the backup series, which also catch a backup that never runs"
	alertrules.CheckPromQL(t, filepath.Join("..", "..", "alerts"), alertrules.PromQL{
		Build: func(tb testing.TB, read alertrules.ConditionRead) *measure.Registry {
			tb.Helper()
			m, err := newMetrics(&obs.Failures{}, read, time.Now)
			if err != nil {
				t.Fatal(err)
			}
			all := openAll(t, testPaths(t, t.TempDir()))
			t.Cleanup(func() { _ = all.close() })
			db := all.library
			set, err := mediasource.NewSet(nil, nil, mediasource.Deps{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(set.Close)
			sc := scan.New(scan.Deps{Store: scan.Library{Store: db}, Status: st, Schedule: rigSchedule}, set)
			if err := m.Register(append(sc.Collectors(), db.Metrics(), all.backups.Metrics())...); err != nil {
				t.Fatal(err)
			}
			return m.Registry()
		},
		Read:  conditionRead(st),
		Codes: status.Codes,
		NoRule: map[string]string{
			string(status.CodeSearchesPaused):          "a person halted them, and the page says so",
			string(status.CodeRestartPending):          "a requested restart, which the operator makes when convenient",
			backup.CondFolderGone:                      stale,
			backup.CondFailed:                          stale,
			backup.CondLate:                            stale,
			backup.CondOldStay:                         stale,
			sqlitestore.CondNearFull:                   "trouvere gives its databases no limit",
			sqlitestore.CondDiskLow:                    "trouvere still works, and the status shows it",
			string(status.CodeDataReachWide):           "trouvere works on, and the status shows it",
			sqlitestore.CondLogLong:                    "trouvere still works, and the status shows it",
			string(status.CodeTLSLeafFileUnwritten):    "the serving certificate in use still serves, and the status header shows the condition",
			string(status.CodeTLSCandidateRootInvalid): "the live root keeps signing, stage-root and activate-root refuse the candidate in words, and the status header shows it",
			string(status.CodeUnconfirmed):             "only old backups stay longer meanwhile, and the status shows it",
			"login_service_not_asked":                  "a provider that cannot be asked, and people sign in once a week then; the status shows it",
			"tls_files_expiring":                       "never raised: trouvere takes no certificate from outside",
			"tls_files_failing":                        "never raised: trouvere takes no certificate from outside",
			"host_list_empty":                          "never raised: an empty host list is the supported first-run setup, reached by the IP address",
			"host_list_refused":                        "never raised: a save and a start check every name",
			"host_setting_refused":                     "never raised: a save and a start check every name",
			"trusted_proxies_refused":                  "never raised: a save and a start check every entry",
		},
		QuietErrors: map[string]string{
			"condition.state.began":         "the alert of its condition rings",
			"condition.state.changed":       "the alert of its condition rings",
			"condition.state.stands":        "the alert of its condition rings",
			"store.file.open_failed":        "TrouvereStoreWriteFailing rings",
			"store.library.lost":            "TrouvereStoreWriteFailing rings",
			"store.key.missing":             "TrouvereKeyFileMissing rings",
			"store.key.foreign":             "TrouvereKeyFileMissing rings",
			"store.key.unusable":            "TrouvereKeyFileMissing rings",
			"store.key.older":               "TrouvereKeyFileMissing rings",
			"write.folder.refused":          "TrouvereMediaUnwritable rings",
			"site.state.changed":            "TrouvereSiteUnusable rings",
			"backup.run.failed":             "the next try is most often good, and TrouvereBackupStale rings once none is",
			"admin.socket.unavailable":      "TrouvereAdminSocketFailed rings",
			"admin.command.failed":          "whoever typed the command reads it there",
			"backup.failed":                 "the next try is most often good, and TrouvereBackupStale rings once none is",
			"backup.remove_failed":          "nothing is lost, and the status shows it",
			"sqlitestore.damage.found":      "TrouvereStoreWriteFailing rings",
			"sqlitestore.file.not_in_place": "TrouvereStoreWriteFailing rings",
			"callgate.credential.disabled":  "TrouvereSourceUnreachable or TrouvereMediaServerUnusable rings",
			"access.admin.failed":           "whoever typed the command reads it there",
		},
		Released: map[string]string{
			"TrouvereAdminSocketFailed":          "",
			"TrouvereBackupStale":                "",
			"TrouvereDown":                       "",
			"TrouvereErrorLogged":                "",
			"TrouvereHTTP5xx":                    "",
			"TrouvereJobRecordsUnsaved":          "",
			"TrouvereKeyFileMissing":             "",
			"TrouvereLoginServiceSilent":         "",
			"TrouvereMediaServerUnusable":        "",
			"TrouvereMediaUnavailable":           "",
			"TrouvereMediaUnwritable":            "",
			"TrouvereScanStalled":                "",
			"TrouvereSeriesOrderUnread":          "",
			"TrouvereSettingRefused":             "",
			"TrouvereSiteDataStale":              "",
			"TrouvereSiteUnusable":               "",
			"TrouvereSourceDegraded":             "",
			"TrouvereSourceUnreachable":          "",
			"TrouvereStoreWriteFailing":          "",
			"TrouvereSubtitleWritesWaiting":      "",
			"TrouvereTLSReissueFailing":          "",
			"TrouvereTLSRootExpiring":            "",
			"TrouvereTrustedProxiesUnverifiable": "",
			"SubfluxErrorLogged":                 "TrouvereErrorLogged",
			"SubfluxDown":                        "TrouvereDown",
			"SubfluxTargetDown":                  "TrouvereDown",
			"SubfluxTargetAbsent":                "TrouvereDown",
			"SubfluxHTTP5xx":                     "TrouvereHTTP5xx",
			"SubfluxSiteUnusable":                "TrouvereSiteUnusable",
			"SubfluxProviderUnusable":            "TrouvereSiteUnusable",
			"SubfluxMediaUnavailable":            "TrouvereMediaUnavailable",
			"SubfluxSourceUnreachable":           "TrouvereSourceUnreachable",
			"SubfluxScanStalled":                 "TrouvereScanStalled",
			"SubfluxStoreWriteFailing":           "TrouvereStoreWriteFailing",
			"SubfluxBackupStale":                 "TrouvereBackupStale",
			"SubfluxKeyFileMissing":              "TrouvereKeyFileMissing",
			"SubfluxLoginServiceSilent":          "TrouvereLoginServiceSilent",
			"SubfluxConfigNotLive":               "TrouvereSettingRefused",
			"SubfluxConfigFailed":                "TrouvereSettingRefused",
			"SubfluxSettingRefused":              "TrouvereSettingRefused",
			"SubfluxAdminSocketFailed":           "TrouvereAdminSocketFailed",
			"SubfluxJobRecordsUnsaved":           "TrouvereJobRecordsUnsaved",
			"SubfluxSubtitleWritesWaiting":       "TrouvereSubtitleWritesWaiting",
			"SubfluxSiteDataStale":               "TrouvereSiteDataStale",
			"SubfluxProviderDataStale":           "TrouvereSiteDataStale",
			"SubfluxSourceDegraded":              "TrouvereSourceDegraded",
			"SubfluxSeriesOrderUnread":           "TrouvereSeriesOrderUnread",
			"SubfluxSourceOverlapping":           "removed: two sources may list the same videos",
			"SubfluxMediaServerUnusable":         "TrouvereMediaServerUnusable",
			"SubfluxTrustedProxyRefused":         "removed: a save refuses such an entry",
			"SubfluxTrustedProxiesUnverifiable":  "TrouvereTrustedProxiesUnverifiable",
			"SubfluxTLSRootExpiring":             "TrouvereTLSRootExpiring",
			"SubfluxTLSReissueFailing":           "TrouvereTLSReissueFailing",
			"SubfluxConditionActive": "removed: split into one rule per code, TrouvereConfigNotLive, TrouvereAdminSocketFailed, " +
				"TrouvereJobRecordsUnsaved, TrouvereSubtitleWritesWaiting, TrouvereSiteDataStale, TrouvereSourceDegraded " +
				"and TrouvereMediaServerUnusable",
			"SubfluxProviderCredentialsRejected": "TrouvereSiteUnusable",
			"SubfluxMediaUnwritable":             "TrouvereMediaUnwritable",
		},
	})
}
