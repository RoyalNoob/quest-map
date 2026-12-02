# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 167 files · ~195,937 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2173 nodes · 8970 edges · 125 communities (81 shown, 44 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1369 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8f092a33`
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
- board.Record
- .DocsShow
- Running
- .saveConfig
- Open
- Service
- testing.T
- bridge
- Server
- sync.Mutex
- ParseQuery
- ParseError
- loadSuiteFile
- claude.go
- Syncer
- newFixture
- app.js
- mcpAgent
- toast
- Task
- yaml.Node
- net/http.Request
- startWithProject
- Project
- fixture
- quest-map
- Index
- NewLockCache
- board.Ledger
- ruleError
- board.Spent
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
- adapter.go
- boardsync/sync_test.go
- Kanzo
- time.Duration
- autostart_windows.go
- HideWindow
- badRequest
- WriteFileAtomic
- suiteNow
- .routes
- LoreRoot
- hub
- t
- stopServer
- vcs.Detector
- git
- quest-map user guide
- Compute
- fixture
- install.sh script
- .kbRoutes
- .handler
- newer
- web/i18n_test.go
- Running
- 8. HTTP API and web UI
- fillDrawer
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
- .FindString
- apiError
- github.com/RoyalNoob/quest-map
- FormatTokens

## God Nodes (most connected - your core abstractions)
1. `Server` - 134 edges
2. `Service` - 97 edges
3. `t()` - 88 edges
4. `Task` - 70 edges
5. `Project` - 67 edges
6. `Index` - 67 edges
7. `el()` - 58 edges
8. `wire()` - 52 edges
9. `api()` - 51 edges
10. `Caller` - 51 edges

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

## Communities (125 total, 44 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.14
Nodes (23): cmdInstall(), sameDir(), cmdAutostart(), boardRoot(), cmdServe(), printRenumbered(), cmdExport(), idNum() (+15 more)

### Community 3 - "main.mjs"
Cohesion: 0.07
Nodes (61): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+53 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.11
Nodes (17): TestPartialTranscriptLineWaits(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), scanTranscript(), subagentFiles(), clientCursor (+9 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.21
Nodes (31): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+23 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (3): NoArgs, langJSON, milestoneSummary

### Community 9 - "board.Record"
Cohesion: 0.23
Nodes (10): appendRecords(), appendRecordsNow(), newID(), readRecords(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), gated(), describe() (+2 more)

### Community 10 - ".DocsShow"
Cohesion: 0.18
Nodes (9): searchTerms(), docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocShowOut, DocsPlace (+1 more)

### Community 11 - "Running"
Cohesion: 0.31
Nodes (9): cmdUsageHook(), cmdFind(), cmdReindex(), localIndex(), Info, Call(), CallJSON(), CallJSONTimeout() (+1 more)

### Community 12 - ".saveConfig"
Cohesion: 0.10
Nodes (11): Guide, KBConfig, Milestone, ProjectConfig, CleanRepoPath(), Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames() (+3 more)

### Community 13 - "Open"
Cohesion: 0.07
Nodes (40): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles() (+32 more)

### Community 14 - "Service"
Cohesion: 0.07
Nodes (44): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), Claim, splitList(), dur(), agentCheck(), checkAgentMayChange() (+36 more)

### Community 15 - "testing.T"
Cohesion: 0.08
Nodes (52): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+44 more)

### Community 16 - "bridge"
Cohesion: 0.21
Nodes (5): cmdMCP(), Run(), NewSessionID(), bridge, Options

### Community 17 - "Server"
Cohesion: 0.09
Nodes (7): builtinCatalog(), errString(), writeJSON(), FeedbackIn, i18nProblem, pluginList, Server

### Community 18 - "sync.Mutex"
Cohesion: 0.12
Nodes (9): lockLines(), orUnknown(), TestLockLines(), brief, LockOut, LockState, TaskDetail, workdir (+1 more)

### Community 19 - "ParseQuery"
Cohesion: 0.29
Nodes (6): ParseQuery(), splitWords(), TestParseQuery(), TestUnder(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 21 - "loadSuiteFile"
Cohesion: 0.44
Nodes (9): deleteSuiteFile(), loadSuiteFile(), openSuiteEditor(), refreshSuite(), saveSuiteFile(), suiteDirty(), suiteError(), suiteFileState() (+1 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "Syncer"
Cohesion: 0.25
Nodes (5): Settings, Status, binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.08
Nodes (41): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestGuidesDoneWhen(), gitRepo() (+33 more)

### Community 25 - "app.js"
Cohesion: 0.06
Nodes (51): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), cap(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS (+43 more)

### Community 27 - "toast"
Cohesion: 0.13
Nodes (34): boardFilter(), boardQuery(), createProject(), fillProjectLists(), filterTerms(), knownAssignees(), loadBoard(), loadPlugins() (+26 more)

### Community 28 - "Task"
Cohesion: 0.07
Nodes (21): Board, Project, noteRecordText(), signed(), TestNoteRecordTextKeepsCannotContinue(), TestRemoveWithRetry(), removeNow(), removeWithRetry() (+13 more)

### Community 29 - "yaml.Node"
Cohesion: 0.22
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 30 - "net/http.Request"
Cohesion: 0.12
Nodes (7): RemoveFile(), ValidKey(), isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (38): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+30 more)

### Community 32 - "Project"
Cohesion: 0.07
Nodes (29): Checked, Source, PageQuery, cleanSources(), ParsePage(), ValidSlug(), globMatch(), MatchFrom() (+21 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 35 - "Index"
Cohesion: 0.06
Nodes (27): fileInfo, Index, ParseProblem, pendingEdit, seenMark, assetName(), containsStr(), deleteTask() (+19 more)

### Community 36 - "NewLockCache"
Cohesion: 0.16
Nodes (14): lfsEnv(), Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLFSEnvKeepsCredentialHelper(), TestLockCache() (+6 more)

### Community 37 - "board.Ledger"
Cohesion: 0.29
Nodes (3): link, 8.5 UI plugins (after v1, M10–M11), resolveOwner()

### Community 39 - "board.Spent"
Cohesion: 0.22
Nodes (5): countsUsage(), measuredSessions(), SumUsage(), sumUsage(), TestSpentUsesSessionWideMeasuredSet()

### Community 40 - "time.Time"
Cohesion: 0.04
Nodes (45): lockEntry, AgentRules, BoardConfig, Edit, HandEdit, LogEntry, TaskDefaults, statusRank() (+37 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (12): default_key(), log_line(), main(), ref(), rewrite(), sub(), _numeric(), parse_time() (+4 more)

### Community 42 - "Suite"
Cohesion: 0.15
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.12
Nodes (23): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+15 more)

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
Cohesion: 0.22
Nodes (8): pathResolver, unrealResolver, cleanSegments(), entryName(), fileExists(), findPlugin(), hasDrive(), uprojectDir()

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.15
Nodes (13): Doc, Entry, Linked, Set, Target, DocsScan, cutFrontMatter(), isFolderPage() (+5 more)

### Community 52 - "adapter.go"
Cohesion: 0.24
Nodes (7): CheckVCS(), AssetResolver, keys(), LockProviderNamed(), Resolver(), TestPathResolverAndRegistry(), TestUnrealResolver()

### Community 53 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 55 - "time.Duration"
Cohesion: 0.21
Nodes (8): Metrics, row, taskStats, median(), ratio(), cell(), newRateLimiter(), rateLimiter

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - "HideWindow"
Cohesion: 0.33
Nodes (5): startDetached(), startDetached(), hideWindow(), hideWindow(), HideWindow()

### Community 58 - "badRequest"
Cohesion: 0.17
Nodes (5): ContentHash(), badRequest(), decode(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.17
Nodes (9): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin(), Release (+1 more)

### Community 61 - "suiteNow"
Cohesion: 0.13
Nodes (35): applyNewTemplate(), applyShow(), applyWords(), closeDrawer(), createTask(), currentView(), customValues(), deleteView() (+27 more)

### Community 62 - ".routes"
Cohesion: 0.24
Nodes (4): CheckVersion(), cleanList(), nonNil(), nonNilMap()

### Community 63 - "LoreRoot"
Cohesion: 0.40
Nodes (4): loreRemote(), LoreRoot(), TestLoreDetector(), writeLoreWorkspace()

### Community 64 - "hub"
Cohesion: 0.25
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 65 - "t"
Cohesion: 0.17
Nodes (23): archiveNote(), closeProjectMenu(), docsNote(), fillParts(), fmtDuration(), med(), msRow(), openDeleteProject() (+15 more)

### Community 66 - "stopServer"
Cohesion: 0.50
Nodes (5): cmdStop(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree()

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 68 - "git"
Cohesion: 0.14
Nodes (11): gitLFS, Branch(), git(), hasTask(), missing(), Revision(), under(), GitRoot() (+3 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "Compute"
Cohesion: 0.18
Nodes (20): Group, Options, Price, Prices, Query, QueueDay, Report, analyze() (+12 more)

### Community 71 - "fixture"
Cohesion: 0.43
Nodes (7): deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestSinceAndTask()

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.21
Nodes (10): AcquireLock(), infoPath(), ReadInfo(), removeInfo(), runDir(), WriteInfo(), TestRunDirIsOwnerOnly(), TestStartRemovesStaleServerJSON() (+2 more)

### Community 89 - "8. HTTP API and web UI"
Cohesion: 0.40
Nodes (5): 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8. HTTP API and web UI

### Community 90 - "fillDrawer"
Cohesion: 0.38
Nodes (7): fillDrawer(), fmtTokens(), renderMarkdown(), renderPreview(), setPipelineChoice(), spentText(), taskLinks()

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.10
Nodes (14): Term, token, isKeyword(), Keys(), ParseFields(), searchable(), tokenize(), unquote() (+6 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "localIndex"
Cohesion: 0.50
Nodes (4): LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 97 - "lore"
Cohesion: 0.22
Nodes (9): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+1 more)

### Community 101 - "lockable"
Cohesion: 0.14
Nodes (15): lockCall, cleanLockPath(), cmdError(), hasGitLFS(), hasLockable(), lockable(), parseLFSLocks(), parseLoreLocks() (+7 more)

### Community 103 - "api"
Cohesion: 0.14
Nodes (39): api(), connectEvents(), createPage(), deleteProject(), docURL(), drawerAction(), editPage(), el() (+31 more)

### Community 107 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 124 - "FormatTokens"
Cohesion: 0.67
Nodes (3): FormatTokens(), TestFormatTokens(), trimZero()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 287 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **44 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `hub`, `localIndex`, `Project`, `Index`, `server.go`, `.kbRoutes`, `Running`, `Open`, `Service`, `.FindString`, `sync.Mutex`, `.handler`, `time.Duration`, `Syncer`, `.routes`, `badRequest`, `net/http.Request`, `startWithProject`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `Service`, `server.go`, `time.Time`, `.DocsShow`, `connect`, `Open`, `.FindString`, `Server`, `sync.Mutex`, `Task`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **Should `run` be split into smaller, more focused modules?**
  _Cohesion score 0.1396011396011396 - nodes in this community are weakly interconnected._