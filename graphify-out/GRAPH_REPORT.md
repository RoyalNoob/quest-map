# Graph Report - quest-map  (2026-12-09)

## Corpus Check
- 173 files · ~202,988 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2231 nodes · 9242 edges · 130 communities (83 shown, 47 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1386 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e9e5870b`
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
- .commitLocked
- adapter/locks_test.go
- Index
- board.Project
- Info
- yaml.Node
- testBoard
- .Locks
- .apiWarnings
- Caller
- quest-map
- ParseError
- t
- claude.go
- boardsync.Syncer
- newFixture
- app.js
- mcpAgent
- bridge
- context.Context
- Status
- net/http.Request
- startWithProject
- Project
- fixture
- Start
- Task
- .DocsShow
- time.Time
- ruleError
- cmdStats
- .handler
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
- .WritePage
- ParseFields
- Kanzo
- .FindString
- autostart_windows.go
- slowProvider
- badRequest
- WriteFileAtomic
- openTask
- .routes
- Compute
- git
- fillDrawer
- add
- vcs.Detector
- .RepoLink
- quest-map user guide
- time.Duration
- board.Record
- install.sh script
- Resolver
- github.com/RoyalNoob/quest-map/internal/board.Project
- .check
- web/i18n_test.go
- hub
- .sync
- .handler
- headerTransport
- api.js
- os/exec.Cmd
- workdirs
- cmdUpdate
- ParseQuery
- lore
- net/http.Request
- LoreRoot
- api
- projectJSON
- ParseFields
- .apiMeta
- TasksOut
- apiError
- github.com/RoyalNoob/quest-map
- .attachmentDir
- 8. HTTP API and web UI
- filter_test.go
- boardsync/sync_test.go
- openProjectMenu

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 101 edges
3. `t()` - 94 edges
4. `Task` - 70 edges
5. `el()` - 62 edges
6. `Caller` - 54 edges
7. `wire()` - 54 edges
8. `api()` - 53 edges
9. `newFixture()` - 50 edges
10. `toast()` - 43 edges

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

## Communities (130 total, 47 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.20
Nodes (17): cmdInstall(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex(), cmdServe() (+9 more)

### Community 3 - "main.mjs"
Cohesion: 0.07
Nodes (61): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+53 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - ".IngestTranscript"
Cohesion: 0.13
Nodes (12): claimRank(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore (+4 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.21
Nodes (31): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+23 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (7): Price, FormatTokens(), TestFormatTokens(), trimZero(), NoArgs, langJSON, milestoneSummary

### Community 9 - ".commitLocked"
Cohesion: 0.17
Nodes (9): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), removeWithRetry(), firstRun(), laterRun(), ptrTo() (+1 more)

### Community 10 - "adapter/locks_test.go"
Cohesion: 0.15
Nodes (17): LockCache, lockCall, lockEntry, cleanLockPath(), Match(), NewLockCache(), parseLFSLocks(), parseLoreLocks() (+9 more)

### Community 11 - "Index"
Cohesion: 0.05
Nodes (27): Change, fileInfo, ParseProblem, Renumbered, Watcher, assetName(), containsStr(), deleteTask() (+19 more)

### Community 12 - "board.Project"
Cohesion: 0.09
Nodes (6): KBConfig, Milestone, ProjectConfig, dirExists(), CleanRepoPath(), TestCleanRepoPath()

### Community 13 - "Info"
Cohesion: 0.13
Nodes (19): cmdStop(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), Info, infoPath() (+11 more)

### Community 14 - "yaml.Node"
Cohesion: 0.20
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 15 - "testBoard"
Cohesion: 0.07
Nodes (57): TestStopWithNoServer(), TestRemoveWithRetry(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard() (+49 more)

### Community 16 - ".Locks"
Cohesion: 0.27
Nodes (6): Lock, LockProvider, CheckVCS(), keys(), LockProviderNamed(), TestPathResolverAndRegistry()

### Community 18 - "Caller"
Cohesion: 0.10
Nodes (32): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), Claim, dur(), agentCheck(), checkAgentMayChange(), join() (+24 more)

### Community 19 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 21 - "t"
Cohesion: 0.12
Nodes (43): archiveNote(), closeDrawer(), createPage(), deleteSuiteFile(), docsNote(), editPage(), fmtDateTime(), fmtDuration() (+35 more)

### Community 22 - "claude.go"
Cohesion: 0.21
Nodes (11): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallKeepsLargeNumbersAndPassesBoard() (+3 more)

### Community 23 - "boardsync.Syncer"
Cohesion: 0.30
Nodes (5): Settings, Status, LastWrite(), New(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.06
Nodes (55): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+47 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (57): ALL_TASKS, allFields(), applyTheme(), applyView(), boardKey(), cap(), cost(), DEFAULT_FIELDS (+49 more)

### Community 27 - "bridge"
Cohesion: 0.21
Nodes (5): cmdMCP(), Run(), NewSessionID(), bridge, Options

### Community 28 - "context.Context"
Cohesion: 0.16
Nodes (14): cmdError(), hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), TestLockableNested() (+6 more)

### Community 29 - "Status"
Cohesion: 0.12
Nodes (13): AgentRules, BoardConfig, Edit, HandEdit, loadBoardConfig(), editList(), CleanCustom(), CleanName() (+5 more)

### Community 30 - "net/http.Request"
Cohesion: 0.13
Nodes (6): RemoveFile(), ValidKey(), pluginCSP(), portOf(), pluginList, Server

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (39): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+31 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (26): Checked, Source, PageQuery, cleanSources(), globMatch(), MatchFrom(), Check(), Find() (+18 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.07
Nodes (42): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles() (+34 more)

### Community 35 - "Task"
Cohesion: 0.08
Nodes (17): LogEntry, Retargeted, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), normID() (+9 more)

### Community 36 - ".DocsShow"
Cohesion: 0.18
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 37 - "time.Time"
Cohesion: 0.08
Nodes (24): toExport(), writeMarkdown(), pendingEdit, seenMark, newID(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), Pipeline (+16 more)

### Community 39 - "cmdStats"
Cohesion: 0.22
Nodes (10): cmdExport(), idNum(), parseFlags(), statusRank(), cmdStats(), pickProject(), LoadSettings(), TestLoadSettings() (+2 more)

### Community 40 - ".handler"
Cohesion: 0.17
Nodes (3): isUserError(), isUIAsset(), apiFunc

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.15
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.22
Nodes (13): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+5 more)

### Community 44 - "store"
Cohesion: 0.12
Nodes (30): boardQuery(), chosenLang(), knownAssignees(), loadLang(), loadMeta(), loadPlugins(), main(), mountPlugin() (+22 more)

### Community 46 - "suite_test.go"
Cohesion: 0.19
Nodes (16): Add(), BuiltinText(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines() (+8 more)

### Community 47 - "autostart_other.go"
Cohesion: 0.50
Nodes (7): autostartOff(), autostartOn(), autostartStatus(), systemctl(), systemdQuote(), unitFile(), unitPath()

### Community 48 - "adapter.go"
Cohesion: 0.22
Nodes (8): pathResolver, unrealResolver, cleanSegments(), entryName(), fileExists(), findPlugin(), hasDrive(), uprojectDir()

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.10
Nodes (13): Doc, cutFrontMatter(), isFolderPage(), links(), NewSet(), Parse(), stripCode(), TestParse() (+5 more)

### Community 52 - ".WritePage"
Cohesion: 0.24
Nodes (5): ParsePage(), Slugify(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug()

### Community 53 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 58 - "badRequest"
Cohesion: 0.17
Nodes (5): ContentHash(), badRequest(), decode(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.13
Nodes (12): releasesFile, TestWriteFileAtomic(), removeNow(), renameWithRetry(), withRetry(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow() (+4 more)

### Community 61 - "openTask"
Cohesion: 0.12
Nodes (43): blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys(), closeQuickPick(), column() (+35 more)

### Community 62 - ".routes"
Cohesion: 0.24
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - "Compute"
Cohesion: 0.16
Nodes (19): Options, Prices, taskStats, analyze(), clientName(), Compute(), groupNames(), LoadPrices() (+11 more)

### Community 64 - "git"
Cohesion: 0.22
Nodes (8): gitLFS, TestPagesFromTwoCopiesMerge(), Branch(), git(), Revision(), HideWindow(), GitRoot(), TestGitRoot()

### Community 65 - "fillDrawer"
Cohesion: 0.11
Nodes (34): applyI18n(), applyNewTemplate(), applyShow(), applyWords(), createTask(), currentView(), customValues(), deleteView() (+26 more)

### Community 66 - "add"
Cohesion: 0.22
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 68 - ".RepoLink"
Cohesion: 0.25
Nodes (5): ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "time.Duration"
Cohesion: 0.13
Nodes (13): Group, Metrics, QueueDay, Report, row, median(), ratio(), cell() (+5 more)

### Community 71 - "board.Record"
Cohesion: 0.12
Nodes (13): link, 8.5 UI plugins (after v1, M10–M11), appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), SumUsage(), sumUsage() (+5 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 82 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.12
Nodes (13): Query, Build(), lockLines(), orUnknown(), TestLockLines(), errorf(), InsightsIn, LockOut (+5 more)

### Community 84 - ".check"
Cohesion: 0.21
Nodes (6): hasTask(), missing(), TestUnder(), under(), checker, diffOut

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.33
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 90 - ".handler"
Cohesion: 0.22
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 95 - "cmdUpdate"
Cohesion: 0.16
Nodes (16): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestNewer(), TestUpdateCheck(), assetName(), cmdUpdate(), currentVersion() (+8 more)

### Community 96 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 100 - "net/http.Request"
Cohesion: 0.18
Nodes (3): isLoopback(), decodePage(), pageBody

### Community 101 - "LoreRoot"
Cohesion: 0.40
Nodes (4): loreRemote(), LoreRoot(), TestLoreDetector(), writeLoreWorkspace()

### Community 103 - "api"
Cohesion: 0.14
Nodes (42): api(), boardFilter(), connectEvents(), createProject(), deleteProject(), drawerAction(), fileFeedback(), fillProjectLists() (+34 more)

### Community 105 - "ParseFields"
Cohesion: 0.12
Nodes (9): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), parseTS(), splitList(), yesNo() (+1 more)

### Community 107 - ".apiMeta"
Cohesion: 0.40
Nodes (3): boardZone(), defaultsJSON(), TestBoardZone()

### Community 125 - "8. HTTP API and web UI"
Cohesion: 0.33
Nodes (5): 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8. HTTP API and web UI

### Community 129 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.73
Nodes (5): clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 132 - "openProjectMenu"
Cohesion: 0.47
Nodes (6): closeProjectMenu(), fillParts(), openDeleteProject(), openProjectMenu(), openRenameProject(), projectMenuOutside()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 293 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **47 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `Start`, `mcpAgent`?**
  _High betweenness centrality (0.072) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `net/http.Request` to `.IngestTranscript`, `server.go`, `adapter/locks_test.go`, `Index`, `Info`, `.apiWarnings`, `boardsync.Syncer`, `context.Context`, `startWithProject`, `Project`, `Start`, `cmdStats`, `.handler`, `.FindString`, `badRequest`, `.routes`, `add`, `time.Duration`, `hub`, `.handler`, `net/http.Request`, `.apiMeta`?**
  _High betweenness centrality (0.069) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.06542443064182195 - nodes in this community are weakly interconnected._
- **Should `steps` be split into smaller, more focused modules?**
  _Cohesion score 0.07977207977207977 - nodes in this community are weakly interconnected._