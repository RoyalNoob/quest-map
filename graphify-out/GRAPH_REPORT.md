# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~201,647 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2219 nodes · 9159 edges · 135 communities (91 shown, 44 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1391 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `19c5604f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- quest-map – Spec & Plan
- builds
- io.Writer
- main.mjs
- steps
- .IngestTranscript
- with
- vision/main.mjs
- server.go
- board.Project
- adapter/locks_test.go
- Index
- .saveConfig
- Info
- yaml.Node
- testBoard
- add
- Server
- Caller
- time.Time
- ParseError
- t
- claude.go
- boardsync.Syncer
- newFixture
- app.js
- mcpAgent
- bridge
- context.Context
- Task
- net/http.Request
- startWithProject
- Project
- fixture
- Start
- removeWithRetry
- .DocsShow
- entry
- ruleError
- cmdStats
- time.Time
- kanzo_export.py
- Suite
- connect
- store
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- fixture
- Watcher
- Kanzo
- .FindString
- autostart_windows.go
- slowProvider
- badRequest
- WriteFileAtomic
- openTask
- .routes
- Compute
- Lock
- fillDrawer
- plugins/plugins.go
- vcs.Detector
- removeWithRetry
- quest-map user guide
- time.Duration
- board.Record
- install.sh script
- Resolver
- workdirs
- .check
- web/i18n_test.go
- hub
- .RepoLink
- .handler
- headerTransport
- api.js
- .Find
- New
- cmdUpdate
- .WritePage
- lore
- .kbRoutes
- .handler
- api
- projectJSON
- ParseFields
- os/exec.Cmd
- FormatDuration
- apiError
- github.com/RoyalNoob/quest-map
- time.Location
- 8. HTTP API and web UI
- DiffHandEdit
- .termSQL
- filter_test.go
- boardsync/sync_test.go
- kb/kb_test.go
- openProjectMenu
- .apiMeta
- newer

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 94 edges
4. `Task` - 70 edges
5. `Index` - 67 edges
6. `el()` - 62 edges
7. `wire()` - 54 edges
8. `api()` - 53 edges
9. `Caller` - 52 edges
10. `newFixture()` - 49 edges

## Surprising Connections (you probably didn't know these)
- `4.2 Adapters` --references--> `lore`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/adapter/locks.go
- `4.3 The game-dev suite (`gamedev-unreal`)` --references--> `lore`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/adapter/locks.go
- `How work flows` --references--> `agent`  [INFERRED]
  docs/guide.md → internal/mcpproxy/e2e_test.go
- `2. Concepts` --references--> `agent`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/mcpproxy/e2e_test.go
- `3.6 Activity: usage and status changes` --references--> `agent`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/mcpproxy/e2e_test.go

## Import Cycles
- None detected.

## Communities (135 total, 44 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.16
Nodes (21): cmdInstall(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex(), cmdServe() (+13 more)

### Community 3 - "main.mjs"
Cohesion: 0.07
Nodes (61): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+53 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - ".IngestTranscript"
Cohesion: 0.17
Nodes (9): checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore, HookRequest (+1 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.21
Nodes (31): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+23 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (7): Price, FormatTokens(), TestFormatTokens(), trimZero(), NoArgs, langJSON, milestoneSummary

### Community 9 - "board.Project"
Cohesion: 0.10
Nodes (8): AgentRules, Board, BoardConfig, readRecords(), renameWithRetry(), dirExists(), birthOrigin(), setGuides()

### Community 10 - "adapter/locks_test.go"
Cohesion: 0.28
Nodes (12): lfsEnv(), Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLFSEnvKeepsCredentialHelper(), TestLockCache() (+4 more)

### Community 11 - "Index"
Cohesion: 0.07
Nodes (23): fileInfo, Index, ParseProblem, pendingEdit, seenMark, assetName(), containsStr(), deleteTask() (+15 more)

### Community 12 - ".saveConfig"
Cohesion: 0.12
Nodes (5): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath()

### Community 13 - "Info"
Cohesion: 0.14
Nodes (19): cmdStop(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), Info, infoPath() (+11 more)

### Community 14 - "yaml.Node"
Cohesion: 0.20
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 15 - "testBoard"
Cohesion: 0.08
Nodes (48): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+40 more)

### Community 16 - "add"
Cohesion: 0.20
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 17 - "Server"
Cohesion: 0.12
Nodes (4): builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - "Caller"
Cohesion: 0.10
Nodes (27): Claim, capitalize(), agentCheck(), checkAgentMayChange(), errorf(), join(), line(), notAllowed() (+19 more)

### Community 19 - "time.Time"
Cohesion: 0.19
Nodes (8): noteRecordText(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard(), must()

### Community 21 - "t"
Cohesion: 0.12
Nodes (43): archiveNote(), closeDrawer(), createPage(), deleteSuiteFile(), docsNote(), editPage(), fmtDateTime(), fmtDuration() (+35 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "boardsync.Syncer"
Cohesion: 0.23
Nodes (6): Settings, Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.08
Nodes (46): ParseQuery(), splitWords(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile() (+38 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (57): ALL_TASKS, allFields(), applyTheme(), applyView(), boardKey(), cap(), cost(), DEFAULT_FIELDS (+49 more)

### Community 27 - "bridge"
Cohesion: 0.21
Nodes (5): cmdMCP(), Run(), NewSessionID(), bridge, Options

### Community 28 - "context.Context"
Cohesion: 0.18
Nodes (11): hasGitLFS(), hasLockable(), lockable(), TestHasLockable(), TestLockableNested(), GitEnv(), gitEnv(), GitRemoteEnv() (+3 more)

### Community 29 - "Task"
Cohesion: 0.14
Nodes (10): Edit, editList(), CheckVersion(), CleanCustom(), CleanName(), CleanNames(), Doer, Priority (+2 more)

### Community 30 - "net/http.Request"
Cohesion: 0.17
Nodes (4): RemoveFile(), ValidKey(), pluginCSP(), portOf()

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (39): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+31 more)

### Community 32 - "Project"
Cohesion: 0.09
Nodes (27): Checked, Source, PageQuery, cleanSources(), globMatch(), MatchFrom(), Check(), Find() (+19 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.08
Nodes (32): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), startAgent(), TestProxySurvivesServerRestart() (+24 more)

### Community 36 - ".DocsShow"
Cohesion: 0.16
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 37 - "entry"
Cohesion: 0.22
Nodes (7): scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine, transcriptUsage, spentJSON

### Community 39 - "cmdStats"
Cohesion: 0.22
Nodes (8): cmdStats(), count(), usd(), usdp(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 40 - "time.Time"
Cohesion: 0.11
Nodes (18): cmdExport(), idNum(), statusRank(), toExport(), writeMarkdown(), pickProject(), newID(), TestAppendAfterPartialLine() (+10 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.16
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.17
Nodes (17): Options, Open(), claimedID(), connect(), fixtureWith(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls() (+9 more)

### Community 44 - "store"
Cohesion: 0.12
Nodes (30): boardQuery(), chosenLang(), knownAssignees(), loadLang(), loadMeta(), loadPlugins(), main(), mountPlugin() (+22 more)

### Community 45 - "Live"
Cohesion: 0.33
Nodes (3): NameFor(), NewLive(), Registry

### Community 46 - "suite_test.go"
Cohesion: 0.19
Nodes (16): Add(), BuiltinText(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines() (+8 more)

### Community 47 - "autostart_other.go"
Cohesion: 0.50
Nodes (7): autostartOff(), autostartOn(), autostartStatus(), systemctl(), systemdQuote(), unitFile(), unitPath()

### Community 48 - "adapter.go"
Cohesion: 0.16
Nodes (10): Lock, LockProvider, pathResolver, unrealResolver, cleanSegments(), entryName(), fileExists(), findPlugin() (+2 more)

### Community 49 - "quest-map"
Cohesion: 0.11
Nodes (14): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain, Commands, Credits (+6 more)

### Community 50 - "docs/docs.go"
Cohesion: 0.11
Nodes (13): Doc, cutFrontMatter(), isFolderPage(), links(), NewSet(), Parse(), stripCode(), TestParse() (+5 more)

### Community 52 - "fixture"
Cohesion: 0.29
Nodes (9): note(), ptr(), sharedSession(), TestDecisionDoneReachesTheWaitingTask(), TestDigestIsNotRepeatedNorLostToASibling(), TestHandEditGivesTheSameUpdateAsABoardEdit(), TestPersonEditMidWorkWarnsOnlyThatSubagent(), TestSubagentsSharingASessionGetOnlyTheirTasksUpdates() (+1 more)

### Community 53 - "Watcher"
Cohesion: 0.23
Nodes (4): Change, Watcher, isPageFile(), projectSlugOf()

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 58 - "badRequest"
Cohesion: 0.20
Nodes (6): ContentHash(), badRequest(), decode(), isLoopback(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.17
Nodes (9): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin(), Release (+1 more)

### Community 61 - "openTask"
Cohesion: 0.12
Nodes (43): blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys(), closeQuickPick(), column() (+35 more)

### Community 62 - ".routes"
Cohesion: 0.19
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - "Compute"
Cohesion: 0.13
Nodes (23): Group, Options, Prices, Query, QueueDay, Report, analyze(), Build() (+15 more)

### Community 64 - "Lock"
Cohesion: 0.19
Nodes (9): gitLFS, LockCache, lockCall, lockEntry, cleanLockPath(), cmdError(), parseLFSLocks(), parseLoreLocks() (+1 more)

### Community 65 - "fillDrawer"
Cohesion: 0.11
Nodes (34): applyI18n(), applyNewTemplate(), applyShow(), applyWords(), createTask(), currentView(), customValues(), deleteView() (+26 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 68 - "removeWithRetry"
Cohesion: 0.22
Nodes (5): TestRemoveWithRetry(), removeNow(), removeWithRetry(), withRetry(), safeFileName()

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "time.Duration"
Cohesion: 0.21
Nodes (9): Metrics, row, taskStats, groupNames(), median(), ratio(), cell(), newRateLimiter() (+1 more)

### Community 71 - "board.Record"
Cohesion: 0.17
Nodes (11): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), SumUsage(), sumUsage(), gated(), TestSpentUsesSessionWideMeasuredSet() (+3 more)

### Community 73 - "Resolver"
Cohesion: 0.24
Nodes (7): CheckVCS(), AssetResolver, keys(), LockProviderNamed(), Resolver(), TestPathResolverAndRegistry(), TestUnrealResolver()

### Community 82 - "workdirs"
Cohesion: 0.20
Nodes (7): lockLines(), orUnknown(), TestLockLines(), LockOut, LockState, workdir, workdirs

### Community 84 - ".check"
Cohesion: 0.24
Nodes (8): Branch(), git(), Revision(), HideWindow(), GitRoot(), TestGitRoot(), checker, diffOut

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 89 - ".RepoLink"
Cohesion: 0.28
Nodes (5): ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 90 - ".handler"
Cohesion: 0.20
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 94 - "New"
Cohesion: 0.13
Nodes (16): newBareFixture(), TestLoreServerEndToEnd(), TestLoreWorkspacePicksProject(), TestShowLockedAssetLFS(), New(), NewDetector(), sshHostname(), TestAliasRejectsUnsafeHosts() (+8 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - ".WritePage"
Cohesion: 0.24
Nodes (6): ParsePage(), Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug()

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 101 - ".handler"
Cohesion: 0.20
Nodes (3): isUserError(), isUIAsset(), apiFunc

### Community 103 - "api"
Cohesion: 0.14
Nodes (42): api(), boardFilter(), connectEvents(), createProject(), deleteProject(), drawerAction(), fileFeedback(), fillProjectLists() (+34 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 109 - "FormatDuration"
Cohesion: 0.12
Nodes (12): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), dur(), claimRank(), rowOut(), brief, ClaimOut (+4 more)

### Community 124 - "time.Location"
Cohesion: 0.21
Nodes (8): loadBoardConfig(), IsCustomKey(), KnownKeys(), markerIndex(), ParseIn(), parseLog(), ParseSince(), TestParseSince()

### Community 125 - "8. HTTP API and web UI"
Cohesion: 0.17
Nodes (8): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, resolveOwner()

### Community 127 - "DiffHandEdit"
Cohesion: 0.22
Nodes (7): HandEdit, LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom()

### Community 128 - ".termSQL"
Cohesion: 0.25
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 129 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 131 - "kb/kb_test.go"
Cohesion: 0.33
Nodes (5): missing(), TestParseQuery(), TestUnder(), TestValidRev(), under()

### Community 132 - "openProjectMenu"
Cohesion: 0.47
Nodes (6): closeProjectMenu(), fillParts(), openDeleteProject(), openProjectMenu(), openRenameProject(), projectMenuOutside()

### Community 133 - ".apiMeta"
Cohesion: 0.40
Nodes (3): boardZone(), defaultsJSON(), TestBoardZone()

### Community 134 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 293 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **44 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `.apiMeta`, `server.go`, `Index`, `Info`, `add`, `Caller`, `boardsync.Syncer`, `net/http.Request`, `startWithProject`, `Project`, `Start`, `cmdStats`, `Watcher`, `.FindString`, `badRequest`, `.routes`, `Lock`, `time.Duration`, `hub`, `.handler`, `.kbRoutes`, `.handler`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `Start`, `mcpAgent`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Task` connect `Task` to `removeWithRetry`, `time.Duration`, `board.Record`, `time.Time`, `board.Project`, `server.go`, `Index`, `yaml.Node`, `testBoard`, `Caller`, `time.Time`, `fixture`, `time.Location`, `Compute`, `DiffHandEdit`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.06542443064182195 - nodes in this community are weakly interconnected._