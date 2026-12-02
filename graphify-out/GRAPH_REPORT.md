# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~201,116 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2214 nodes · 9147 edges · 122 communities (77 shown, 45 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1390 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ce41e91c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- quest-map – Spec & Plan
- builds
- io.Writer
- main.mjs
- steps
- Service
- with
- vision/main.mjs
- server.go
- New
- .docsSet
- Index
- .saveConfig
- time.Duration
- wire
- testBoard
- .callerOf
- Server
- Service
- Project
- ParseError
- api
- claude.go
- context.Context
- newFixture
- app.js
- mcpAgent
- store
- loadWarnings
- Task
- net/http.Request
- startWithProject
- Project
- fixture
- Start
- .MovedTo
- Lock
- entry
- ruleError
- board.Record
- Status
- kanzo_export.py
- Suite
- fixture
- label
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- fixture
- .kbRoutes
- Kanzo
- board.Ledger
- autostart_windows.go
- Slugify
- badRequest
- WriteFileAtomic
- openTask
- .routes
- filter_test.go
- fillDrawer
- plugins/plugins.go
- vcs.Detector
- quest-map user guide
- quest-map
- insights/insights.go
- install.sh script
- Resolver
- workdirs
- .check
- web/i18n_test.go
- hub
- .handler
- headerTransport
- api.js
- .termSQL
- cmdUpdate
- FormatDuration
- lore
- NewLockCache
- lockable
- t
- slowProvider
- ParseFields
- os/exec.Cmd
- apiError
- github.com/RoyalNoob/quest-map
- 8. HTTP API and web UI
- boardsync/sync_test.go

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 93 edges
4. `Project` - 75 edges
5. `Task` - 70 edges
6. `Index` - 67 edges
7. `el()` - 62 edges
8. `wire()` - 54 edges
9. `api()` - 52 edges
10. `Caller` - 52 edges

## Surprising Connections (you probably didn't know these)
- `4.2 Adapters` --references--> `lore`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/adapter/locks.go
- `4.3 The game-dev suite (`gamedev-unreal`)` --references--> `lore`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/adapter/locks.go
- `8.5 UI plugins (after v1, M10–M11)` --references--> `link`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/board/ledger.go
- `How work flows` --references--> `agent`  [INFERRED]
  docs/guide.md → internal/mcpproxy/e2e_test.go
- `2. Concepts` --references--> `agent`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/mcpproxy/e2e_test.go

## Import Cycles
- None detected.

## Communities (122 total, 45 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.05
Nodes (54): cmdInstall(), cmdMCP(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex() (+46 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.19
Nodes (9): checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore, HookRequest (+1 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (3): NoArgs, langJSON, milestoneSummary

### Community 9 - "New"
Cohesion: 0.15
Nodes (14): newBareFixture(), TestLoreServerEndToEnd(), TestLoreWorkspacePicksProject(), TestShowLockedAssetLFS(), New(), NewLive(), NewDetector(), testDetector() (+6 more)

### Community 10 - ".docsSet"
Cohesion: 0.21
Nodes (8): searchTerms(), docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocShowOut, DocsPlace

### Community 11 - "Index"
Cohesion: 0.06
Nodes (26): fileInfo, Index, ParseProblem, pendingEdit, Renumbered, seenMark, assetName(), containsStr() (+18 more)

### Community 12 - ".saveConfig"
Cohesion: 0.10
Nodes (7): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), milestoneJSON, projectJSON

### Community 13 - "time.Duration"
Cohesion: 0.18
Nodes (9): Metrics, row, ParseDuration(), TestFormatAndParseDuration(), median(), ratio(), cell(), newRateLimiter() (+1 more)

### Community 14 - "wire"
Cohesion: 0.30
Nodes (14): archiveNote(), docsNote(), idInSearch(), onPaste(), openSettings(), projectNow(), renderDocs(), renderGuideEditor() (+6 more)

### Community 15 - "testBoard"
Cohesion: 0.10
Nodes (30): TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile(), TestRenumberSplitsActivityByMachine(), TestRenumberWithoutOriginsKeepsActivity() (+22 more)

### Community 17 - "Server"
Cohesion: 0.12
Nodes (4): builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - "Service"
Cohesion: 0.08
Nodes (30): capitalize(), errorf(), join(), line(), taskOut(), add(), withMessage(), AdvanceIn (+22 more)

### Community 19 - "Project"
Cohesion: 0.09
Nodes (9): Board, Project, signed(), firstRun(), laterRun(), ptrTo(), TestDemoBoard(), safeFileName() (+1 more)

### Community 21 - "api"
Cohesion: 0.19
Nodes (28): api(), createProject(), deleteProject(), deleteSuiteFile(), fileFeedback(), loadPlugins(), loadProjects(), loadSuiteFile() (+20 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "context.Context"
Cohesion: 0.22
Nodes (6): Settings, Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (48): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy() (+40 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (56): ALL_TASKS, applyI18n(), applyTheme(), applyWords(), boardKey(), cap(), chosenLang(), cost() (+48 more)

### Community 27 - "store"
Cohesion: 0.15
Nodes (27): boardFilter(), boardQuery(), cardKey(), filterTerms(), knownAssignees(), loadBoard(), main(), mountPlugin() (+19 more)

### Community 28 - "loadWarnings"
Cohesion: 0.29
Nodes (10): connectEvents(), loadSync(), loadWarnings(), pluginEvent(), refreshCounts(), renderSync(), scheduleReload(), syncNow() (+2 more)

### Community 29 - "Task"
Cohesion: 0.07
Nodes (31): field, LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), loadBoardConfig() (+23 more)

### Community 30 - "net/http.Request"
Cohesion: 0.12
Nodes (7): RemoveFile(), ValidKey(), isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.07
Nodes (60): TestStopWithNoServer(), noteRecordText(), TestNoteRecordTextKeepsCannotContinue(), TestUsageSuffix(), Parse(), TestAppendLogAddsMissingMarker(), TestCRLFAndBOMArePreserved(), TestEditKeepsUnknownKeysAndComments() (+52 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (27): Checked, Source, PageQuery, cleanSources(), ParsePage(), globMatch(), MatchFrom(), Check() (+19 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.08
Nodes (32): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles(), TestBoardConfigDefaultsAndTimezone() (+24 more)

### Community 36 - "Lock"
Cohesion: 0.18
Nodes (10): Lock, LockCache, lockCall, lockEntry, LockProvider, cleanLockPath(), parseLFSLocks(), parseLoreLocks() (+2 more)

### Community 37 - "entry"
Cohesion: 0.18
Nodes (10): 8.5 UI plugins (after v1, M10–M11), assistantLine(), TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine (+2 more)

### Community 39 - "board.Record"
Cohesion: 0.15
Nodes (14): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), newID(), readRecords(), SumUsage(), sumUsage() (+6 more)

### Community 40 - "Status"
Cohesion: 0.07
Nodes (26): AgentRules, BoardConfig, Edit, HandEdit, statusRank(), toExport(), FindOptions, editList() (+18 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.19
Nodes (6): Adapters, Field, Intake, Pipeline, Template, Words

### Community 43 - "fixture"
Cohesion: 0.10
Nodes (25): Options, Open(), claimedID(), connect(), fixtureWith(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls() (+17 more)

### Community 44 - "label"
Cohesion: 0.16
Nodes (25): allFields(), applyView(), bulkBar(), column(), currentView(), customFields(), deleteView(), doneToggle() (+17 more)

### Community 46 - "suite_test.go"
Cohesion: 0.16
Nodes (17): Add(), BuiltinText(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines() (+9 more)

### Community 47 - "autostart_other.go"
Cohesion: 0.50
Nodes (7): autostartOff(), autostartOn(), autostartStatus(), systemctl(), systemdQuote(), unitFile(), unitPath()

### Community 48 - "adapter.go"
Cohesion: 0.18
Nodes (12): pathResolver, unrealResolver, CheckVCS(), cleanSegments(), entryName(), fileExists(), findPlugin(), hasDrive() (+4 more)

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.10
Nodes (13): Doc, cutFrontMatter(), isFolderPage(), links(), NewSet(), Parse(), stripCode(), TestParse() (+5 more)

### Community 52 - "fixture"
Cohesion: 0.43
Nodes (7): deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestSinceAndTask()

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - "Slugify"
Cohesion: 0.53
Nodes (5): Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug()

### Community 58 - "badRequest"
Cohesion: 0.17
Nodes (5): ContentHash(), badRequest(), decode(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.09
Nodes (17): releasesFile, TestRemoveWithRetry(), TestWriteFileAtomic(), gated(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry() (+9 more)

### Community 61 - "openTask"
Cohesion: 0.14
Nodes (28): blockedChip(), bulkPatch(), cardFor(), cellKeys(), customCell(), customInputs(), drawerAction(), fieldHelp() (+20 more)

### Community 62 - ".routes"
Cohesion: 0.17
Nodes (7): CheckVersion(), boardZone(), cleanList(), defaultsJSON(), nonNil(), nonNilMap(), TestBoardZone()

### Community 63 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 65 - "fillDrawer"
Cohesion: 0.17
Nodes (24): applyNewTemplate(), applyShow(), createTask(), customValues(), discKey(), discShow(), fillDrawer(), fillTemplates() (+16 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.16
Nodes (11): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), validSSHHost(), isLoreScheme() (+3 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 71 - "insights/insights.go"
Cohesion: 0.19
Nodes (21): Group, Options, Price, Prices, Query, QueueDay, Report, taskStats (+13 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 84 - ".check"
Cohesion: 0.13
Nodes (12): gitLFS, Branch(), git(), hasTask(), missing(), Revision(), TestUnder(), under() (+4 more)

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 90 - ".handler"
Cohesion: 0.14
Nodes (4): errString(), writeJSON(), isUIAsset(), FeedbackIn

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

### Community 96 - "FormatDuration"
Cohesion: 0.09
Nodes (19): FormatDuration(), FormatTokens(), TestFormatTokens(), trimZero(), dur(), lockLines(), orUnknown(), TestLockLines() (+11 more)

### Community 97 - "lore"
Cohesion: 0.15
Nodes (12): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+4 more)

### Community 100 - "NewLockCache"
Cohesion: 0.28
Nodes (9): Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+1 more)

### Community 101 - "lockable"
Cohesion: 0.16
Nodes (14): cmdError(), hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), TestLockableNested() (+6 more)

### Community 103 - "t"
Cohesion: 0.12
Nodes (40): closeDrawer(), closeProjectMenu(), closeQuickPick(), createPage(), docURL(), drawGraph(), editPage(), el() (+32 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.25
Nodes (7): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree(), HideWindow()

### Community 128 - "8. HTTP API and web UI"
Cohesion: 0.40
Nodes (5): 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8. HTTP API and web UI

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 291 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **45 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `Project`, `Start`, `io.Writer`, `Lock`, `lockable`, `badRequest`, `server.go`, `fixture`, `Index`, `time.Duration`, `Service`, `.kbRoutes`, `context.Context`, `hub`, `.routes`, `.handler`, `net/http.Request`, `startWithProject`?**
  _High betweenness centrality (0.081) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `Start`, `mcpAgent`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Index` connect `Index` to `Project`, `fixture`, `io.Writer`, `board.Record`, `Status`, `server.go`, `.docsSet`, `fixture`, `time.Duration`, `Server`, `Service`, `docs/docs.go`, `.check`, `Task`, `badRequest`, `.termSQL`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `io.Writer` be split into smaller, more focused modules?**
  _Cohesion score 0.05403508771929825 - nodes in this community are weakly interconnected._