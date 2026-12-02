# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 169 files · ~200,010 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2198 nodes · 9100 edges · 124 communities (78 shown, 46 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1388 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ebb47a28`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- quest-map – Spec & Plan
- builds
- run
- main.mjs
- steps
- Service
- with
- vision/main.mjs
- server.go
- index.Watcher
- .DocsShow
- .m5Routes
- .saveConfig
- Open
- Service
- testing.T
- bridge
- Server
- .Show
- Lock
- ParseError
- api
- claude.go
- Syncer
- newFixture
- app.js
- mcpAgent
- toast
- .commitLocked
- Task
- net/http.Request
- startWithProject
- Project
- fixture
- quest-map
- Index
- New
- entry
- ruleError
- board.Record
- time.Time
- kanzo_export.py
- Suite
- connect
- renderBoard
- Live
- suite_test.go
- autostart_other.go
- .Files
- quest-map
- docs/docs.go
- AssetResolver
- boardsync/sync_test.go
- Kanzo
- time.Duration
- autostart_windows.go
- git
- badRequest
- WriteFileAtomic
- suiteNow
- .routes
- ParseFields
- hub
- t
- plugins/plugins.go
- vcs.Detector
- git
- quest-map user guide
- cmdStats
- fixture
- install.sh script
- .kbRoutes
- workdirs
- newer
- web/i18n_test.go
- Running
- .SetSettings
- headerTransport
- api.js
- .termSQL
- .Locks
- cmdUpdate
- localIndex
- lore
- .MovedTo
- lockable
- api
- slowProvider
- load_tz
- filter_test.go
- .project
- apiError
- github.com/RoyalNoob/quest-map
- FormatTokens

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 92 edges
4. `Task` - 70 edges
5. `Index` - 67 edges
6. `el()` - 61 edges
7. `api()` - 52 edges
8. `wire()` - 52 edges
9. `Caller` - 52 edges
10. `newFixture()` - 49 edges

## Surprising Connections (you probably didn't know these)
- `2. Concepts` --references--> `agent`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/mcpproxy/e2e_test.go
- `3.6 Activity: usage and status changes` --references--> `agent`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/mcpproxy/e2e_test.go
- `4.2 Adapters` --references--> `lore`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/adapter/locks.go
- `4.3 The game-dev suite (`gamedev-unreal`)` --references--> `lore`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/adapter/locks.go
- `5. VCS detection` --references--> `repo_link()`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → scripts/kanzo_export.py

## Import Cycles
- None detected.

## Communities (124 total, 46 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.21
Nodes (18): cmdInstall(), cmdMCP(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex() (+10 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.13
Nodes (12): safeShort(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore (+4 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (4): Price, NoArgs, langJSON, milestoneSummary

### Community 10 - ".DocsShow"
Cohesion: 0.19
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 11 - ".m5Routes"
Cohesion: 0.21
Nodes (4): RemoveFile(), ContentHash(), suiteFileVersion(), writeSuiteFile()

### Community 12 - ".saveConfig"
Cohesion: 0.08
Nodes (14): Board, Guide, KBConfig, Milestone, ProjectConfig, CleanRepoPath(), Slugify(), TestPagesFromTwoCopiesMerge() (+6 more)

### Community 13 - "Open"
Cohesion: 0.09
Nodes (30): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles(), TestBoardConfigDefaultsAndTimezone() (+22 more)

### Community 14 - "Service"
Cohesion: 0.12
Nodes (21): capitalize(), agentCheck(), checkAgentMayChange(), errorf(), join(), line(), notAllowed(), taskOut() (+13 more)

### Community 15 - "testing.T"
Cohesion: 0.07
Nodes (53): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+45 more)

### Community 16 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 17 - "Server"
Cohesion: 0.10
Nodes (7): builtinCatalog(), errString(), writeJSON(), isUIAsset(), FeedbackIn, i18nProblem, Server

### Community 18 - ".Show"
Cohesion: 0.07
Nodes (21): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), searchTerms(), dur(), lockLines(), orUnknown(), TestLockLines() (+13 more)

### Community 19 - "Lock"
Cohesion: 0.21
Nodes (10): lockCall, lockEntry, cleanLockPath(), cmdError(), Match(), parseLFSLocks(), parseLoreLocks(), TestLoreServer() (+2 more)

### Community 21 - "api"
Cohesion: 0.15
Nodes (39): api(), cap(), connectEvents(), createProject(), createTask(), deleteProject(), drawerAction(), fileFeedback() (+31 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "Syncer"
Cohesion: 0.30
Nodes (5): Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (47): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy() (+39 more)

### Community 25 - "app.js"
Cohesion: 0.06
Nodes (47): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS, fieldMap (+39 more)

### Community 27 - "toast"
Cohesion: 0.14
Nodes (27): boardFilter(), boardQuery(), knownAssignees(), loadMeta(), loadPlugins(), main(), mountPlugin(), myName() (+19 more)

### Community 28 - ".commitLocked"
Cohesion: 0.13
Nodes (11): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), TestRemoveWithRetry(), removeWithRetry(), firstRun(), laterRun() (+3 more)

### Community 29 - "Task"
Cohesion: 0.09
Nodes (23): field, LogEntry, birthOrigin(), IsCustomKey(), CheckVersion(), customNode(), flowMap(), Task (+15 more)

### Community 30 - "net/http.Request"
Cohesion: 0.11
Nodes (7): ValidKey(), isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc, pluginList

### Community 31 - "startWithProject"
Cohesion: 0.10
Nodes (37): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+29 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (27): Checked, Source, PageQuery, cleanSources(), ParsePage(), globMatch(), MatchFrom(), Check() (+19 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 35 - "Index"
Cohesion: 0.07
Nodes (25): fileInfo, Index, Options, ParseProblem, pendingEdit, Renumbered, seenMark, assetName() (+17 more)

### Community 36 - "New"
Cohesion: 0.14
Nodes (17): NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline(), newBareFixture() (+9 more)

### Community 37 - "entry"
Cohesion: 0.09
Nodes (15): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, resolveOwner() (+7 more)

### Community 39 - "board.Record"
Cohesion: 0.10
Nodes (24): Options, Prices, taskStats, appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), newID() (+16 more)

### Community 40 - "time.Time"
Cohesion: 0.06
Nodes (33): AgentRules, BoardConfig, Edit, HandEdit, TaskDefaults, statusRank(), toExport(), addedLogLines() (+25 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (12): default_key(), log_line(), main(), ref(), rewrite(), sub(), _numeric(), parse_time() (+4 more)

### Community 42 - "Suite"
Cohesion: 0.13
Nodes (9): milestoneJSON, projectJSON, Adapters, Field, Intake, Labels, Pipeline, Template (+1 more)

### Community 43 - "connect"
Cohesion: 0.11
Nodes (26): claimedID(), connect(), fixtureWith(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession() (+18 more)

### Community 44 - "renderBoard"
Cohesion: 0.10
Nodes (42): allFields(), applyView(), blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys() (+34 more)

### Community 45 - "Live"
Cohesion: 0.33
Nodes (3): NameFor(), NewLive(), Registry

### Community 46 - "suite_test.go"
Cohesion: 0.19
Nodes (16): Add(), BuiltinText(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines() (+8 more)

### Community 47 - "autostart_other.go"
Cohesion: 0.50
Nodes (7): autostartOff(), autostartOn(), autostartStatus(), systemctl(), systemdQuote(), unitFile(), unitPath()

### Community 48 - ".Files"
Cohesion: 0.16
Nodes (14): pathResolver, unrealResolver, CheckVCS(), cleanSegments(), entryName(), fileExists(), findPlugin(), hasDrive() (+6 more)

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.10
Nodes (16): Doc, Entry, Target, DocsScan, cutFrontMatter(), isFolderPage(), links(), NewSet() (+8 more)

### Community 53 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 55 - "time.Duration"
Cohesion: 0.19
Nodes (9): Metrics, row, median(), ratio(), cell(), TestEnsureServerNeverStartsATestBinary(), EnsureServer(), newRateLimiter() (+1 more)

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - "git"
Cohesion: 0.14
Nodes (12): gitLFS, Branch(), git(), Revision(), startDetached(), startDetached(), TestVisionItemsFromTwoCopiesMerge(), hideWindow() (+4 more)

### Community 60 - "WriteFileAtomic"
Cohesion: 0.10
Nodes (14): releasesFile, TestWriteFileAtomic(), removeNow(), renameWithRetry(), withRetry(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow() (+6 more)

### Community 61 - "suiteNow"
Cohesion: 0.12
Nodes (30): applyNewTemplate(), applyShow(), applyWords(), currentView(), customInputs(), customValues(), deleteView(), discKey() (+22 more)

### Community 62 - ".routes"
Cohesion: 0.17
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 64 - "hub"
Cohesion: 0.25
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 65 - "t"
Cohesion: 0.14
Nodes (34): archiveNote(), closeDrawer(), closeProjectMenu(), deleteSuiteFile(), docsNote(), fillParts(), fmtDuration(), guideRow() (+26 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 68 - "git"
Cohesion: 0.24
Nodes (6): hasTask(), missing(), TestUnder(), under(), checker, diffOut

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "cmdStats"
Cohesion: 0.14
Nodes (15): cmdExport(), idNum(), parseFlags(), writeMarkdown(), cmdStats(), pickProject(), Group, Query (+7 more)

### Community 71 - "fixture"
Cohesion: 0.31
Nodes (9): LoadPrices(), deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestLoadPricesMissing() (+1 more)

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.15
Nodes (19): lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), Info, infoPath(), ReadInfo() (+11 more)

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.18
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "localIndex"
Cohesion: 0.40
Nodes (5): localIndex(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 97 - "lore"
Cohesion: 0.15
Nodes (12): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+4 more)

### Community 100 - ".MovedTo"
Cohesion: 0.18
Nodes (3): Retargeted, normID(), safeFileName()

### Community 101 - "lockable"
Cohesion: 0.16
Nodes (13): hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), TestLockableNested(), GitEnv() (+5 more)

### Community 103 - "api"
Cohesion: 0.15
Nodes (28): createPage(), docURL(), drawGraph(), editPage(), el(), fmtDateTime(), folderGraphBar(), freshBadge() (+20 more)

### Community 107 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 109 - ".project"
Cohesion: 0.15
Nodes (7): FindOptions, splitList(), ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 124 - "FormatTokens"
Cohesion: 0.67
Nodes (3): FormatTokens(), TestFormatTokens(), trimZero()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 289 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **46 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.068) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Server` to `hub`, `localIndex`, `Project`, `Index`, `Service`, `server.go`, `index.Watcher`, `.kbRoutes`, `.m5Routes`, `Open`, `.Show`, `time.Duration`, `Syncer`, `Running`, `.routes`, `badRequest`, `net/http.Request`, `startWithProject`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `New`, `server.go`, `time.Time`, `.DocsShow`, `connect`, `.saveConfig`, `.project`, `Service`, `Server`, `.Show`, `workdirs`, `.routes`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._