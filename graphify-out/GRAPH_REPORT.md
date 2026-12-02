# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~200,599 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2205 nodes · 9125 edges · 129 communities (86 shown, 43 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1393 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4f97c1a0`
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
- Board
- Project
- .m5Routes
- .saveConfig
- Open
- Service
- testing.T
- bridge
- Server
- TaskOut
- Board
- ParseError
- t
- claude.go
- context.Context
- newFixture
- app.js
- mcpAgent
- toast
- .commitLocked
- yaml.Node
- net/http.Request
- startWithProject
- Project
- fixture
- index.Watcher
- Index
- .Rebuild
- entry
- ruleError
- board.Record
- Status
- kanzo_export.py
- Suite
- connect
- renderBoard
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- github.com/RoyalNoob/quest-map/internal/board.Project
- git
- Kanzo
- time.Duration
- autostart_windows.go
- .check
- badRequest
- WriteFileAtomic
- suiteNow
- .routes
- filter_test.go
- hub
- wire
- plugins/plugins.go
- vcs.Detector
- github.com/RoyalNoob/quest-map/internal/board.Actor
- quest-map user guide
- Report
- fixture
- install.sh script
- Resolver
- workdirs
- newer
- web/i18n_test.go
- Running
- Running
- .handler
- headerTransport
- api.js
- .termSQL
- loadWarnings
- cmdUpdate
- add
- lore
- .MovedTo
- lockable
- el
- .refreshLocked
- .Ledger
- os/exec.Cmd
- .project
- apiError
- github.com/RoyalNoob/quest-map
- ParseQuery
- LoreRoot
- .Locks
- 8. HTTP API and web UI

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 92 edges
4. `Project` - 71 edges
5. `Task` - 70 edges
6. `Index` - 67 edges
7. `el()` - 61 edges
8. `wire()` - 53 edges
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

## Communities (129 total, 43 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.20
Nodes (19): cmdInstall(), sameDir(), cmdAutostart(), boardRoot(), cmdServe(), cmdExport(), idNum(), parseFlags() (+11 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.16
Nodes (11): checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore, HookRequest (+3 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (7): Price, FormatTokens(), TestFormatTokens(), trimZero(), NoArgs, langJSON, milestoneSummary

### Community 9 - "Board"
Cohesion: 0.10
Nodes (17): AgentRules, BoardConfig, LogEntry, TaskDefaults, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline() (+9 more)

### Community 10 - "Project"
Cohesion: 0.09
Nodes (18): Project, globMatch(), MatchFrom(), docOut(), hasTags(), findGuide(), guideTaskBody(), problemText() (+10 more)

### Community 11 - ".m5Routes"
Cohesion: 0.27
Nodes (3): ContentHash(), suiteFileVersion(), writeSuiteFile()

### Community 12 - ".saveConfig"
Cohesion: 0.09
Nodes (8): Guide, KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), milestoneJSON, projectJSON

### Community 13 - "Open"
Cohesion: 0.07
Nodes (38): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), Open() (+30 more)

### Community 14 - "Service"
Cohesion: 0.13
Nodes (22): Claim, agentCheck(), checkAgentMayChange(), join(), line(), notAllowed(), sameClaim(), spentText() (+14 more)

### Community 15 - "testing.T"
Cohesion: 0.07
Nodes (54): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+46 more)

### Community 16 - "bridge"
Cohesion: 0.21
Nodes (5): cmdMCP(), Run(), NewSessionID(), bridge, Options

### Community 17 - "Server"
Cohesion: 0.11
Nodes (4): builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - "TaskOut"
Cohesion: 0.18
Nodes (7): rowOut(), brief, ClaimOut, SpentOut, TaskDetail, TaskOut, TasksOut

### Community 19 - "Board"
Cohesion: 0.12
Nodes (8): Board, TestRemoveWithRetry(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry(), dirExists(), TestTrashProject()

### Community 21 - "t"
Cohesion: 0.15
Nodes (43): api(), createPage(), createProject(), createTask(), deleteProject(), deleteSuiteFile(), discKey(), editPage() (+35 more)

### Community 22 - "claude.go"
Cohesion: 0.21
Nodes (11): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallKeepsLargeNumbersAndPassesBoard() (+3 more)

### Community 23 - "context.Context"
Cohesion: 0.07
Nodes (23): countingProvider, gitLFS, LockCache, lockCall, lockEntry, slowProvider, Settings, Status (+15 more)

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (52): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+44 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (50): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), cap(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS (+42 more)

### Community 27 - "toast"
Cohesion: 0.12
Nodes (31): boardFilter(), boardQuery(), closeDrawer(), drawerAction(), knownAssignees(), loadBoard(), loadMeta(), loadPlugins() (+23 more)

### Community 28 - ".commitLocked"
Cohesion: 0.16
Nodes (10): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard() (+2 more)

### Community 29 - "yaml.Node"
Cohesion: 0.17
Nodes (14): field, IsCustomKey(), customNode(), flowMap(), isEmptyNode(), KnownKeys(), listField(), listNode() (+6 more)

### Community 30 - "net/http.Request"
Cohesion: 0.12
Nodes (7): RemoveFile(), ValidKey(), isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.10
Nodes (37): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+29 more)

### Community 32 - "Project"
Cohesion: 0.09
Nodes (25): Checked, Source, PageQuery, FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), cleanSources(), ParsePage() (+17 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 35 - "Index"
Cohesion: 0.12
Nodes (8): Index, ParseProblem, pendingEdit, seenMark, containsStr(), isTaskFileName(), taskFiles(), truncRunes()

### Community 36 - ".Rebuild"
Cohesion: 0.20
Nodes (9): assetName(), deleteTask(), insertActivity(), insertReleases(), insertRepos(), nullStr(), ts(), loadPagesTx() (+1 more)

### Community 37 - "entry"
Cohesion: 0.21
Nodes (8): TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine, transcriptUsage, spentJSON

### Community 39 - "board.Record"
Cohesion: 0.11
Nodes (21): Options, Prices, taskStats, appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), SumUsage() (+13 more)

### Community 40 - "Status"
Cohesion: 0.08
Nodes (26): Edit, HandEdit, statusRank(), toExport(), newID(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), editList() (+18 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.15
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.20
Nodes (15): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+7 more)

### Community 44 - "renderBoard"
Cohesion: 0.10
Nodes (44): allFields(), applyView(), blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys() (+36 more)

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
Cohesion: 0.22
Nodes (8): pathResolver, unrealResolver, cleanSegments(), entryName(), fileExists(), findPlugin(), hasDrive(), uprojectDir()

### Community 49 - "quest-map"
Cohesion: 0.11
Nodes (14): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain, Commands, Credits (+6 more)

### Community 50 - "docs/docs.go"
Cohesion: 0.10
Nodes (13): Doc, cutFrontMatter(), isFolderPage(), links(), NewSet(), Parse(), stripCode(), TestParse() (+5 more)

### Community 52 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.16
Nodes (8): lockLines(), orUnknown(), TestLockLines(), capitalize(), errorf(), LockOut, LockState, RecordReleaseIn

### Community 53 - "git"
Cohesion: 0.21
Nodes (11): Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), Branch(), git(), Revision(), TestVisionItemsFromTwoCopiesMerge() (+3 more)

### Community 55 - "time.Duration"
Cohesion: 0.18
Nodes (8): median(), ratio(), newRateLimiter(), LoadSettings(), TestLoadSettings(), IntakeSettings, rateLimiter, Settings

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - ".check"
Cohesion: 0.24
Nodes (5): missing(), TestUnder(), under(), checker, diffOut

### Community 58 - "badRequest"
Cohesion: 0.18
Nodes (4): badRequest(), decode(), decodePage(), pageBody

### Community 60 - "WriteFileAtomic"
Cohesion: 0.17
Nodes (9): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin(), Release (+1 more)

### Community 61 - "suiteNow"
Cohesion: 0.19
Nodes (18): applyWords(), currentView(), customInputs(), deleteView(), discShow(), fieldHelp(), fillTemplates(), newTaskFrom() (+10 more)

### Community 62 - ".routes"
Cohesion: 0.24
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 64 - "hub"
Cohesion: 0.25
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 65 - "wire"
Cohesion: 0.17
Nodes (22): applyNewTemplate(), applyShow(), archiveNote(), customValues(), docsNote(), guideRow(), idInSearch(), listDiff() (+14 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 68 - "github.com/RoyalNoob/quest-map/internal/board.Actor"
Cohesion: 0.22
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "Report"
Cohesion: 0.22
Nodes (9): Group, Metrics, QueueDay, Report, row, cell(), count(), usd() (+1 more)

### Community 71 - "fixture"
Cohesion: 0.31
Nodes (9): LoadPrices(), deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestLoadPricesMissing() (+1 more)

### Community 73 - "Resolver"
Cohesion: 0.24
Nodes (7): CheckVCS(), AssetResolver, keys(), LockProviderNamed(), Resolver(), TestPathResolverAndRegistry(), TestUnrealResolver()

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.17
Nodes (13): lockFree(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), infoPath(), ReadInfo(), removeInfo(), runDir() (+5 more)

### Community 89 - "Running"
Cohesion: 0.20
Nodes (14): cmdUsageHook(), cmdFind(), cmdReindex(), localIndex(), printRenumbered(), cmdFeedback(), Renumbered, TestEnsureServerNeverStartsATestBinary() (+6 more)

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.10
Nodes (14): Term, token, isKeyword(), Keys(), ParseFields(), searchable(), tokenize(), unquote() (+6 more)

### Community 94 - "loadWarnings"
Cohesion: 0.29
Nodes (10): connectEvents(), loadSync(), loadWarnings(), pluginEvent(), refreshCounts(), renderSync(), scheduleReload(), syncNow() (+2 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "add"
Cohesion: 0.22
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 100 - ".MovedTo"
Cohesion: 0.13
Nodes (5): Retargeted, normID(), safeFileName(), CheckVersion(), Task

### Community 101 - "lockable"
Cohesion: 0.09
Nodes (23): hasGitLFS(), hasLockable(), lfsEnv(), lockable(), Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks() (+15 more)

### Community 103 - "el"
Cohesion: 0.13
Nodes (29): closeProjectMenu(), docURL(), drawGraph(), el(), fillDrawer(), fillParts(), fillProjectLists(), fmtTokens() (+21 more)

### Community 104 - ".refreshLocked"
Cohesion: 0.50
Nodes (5): fileInfo, isCanonical(), pickKeeper(), readFileRetry(), readTaskFile()

### Community 107 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 109 - ".project"
Cohesion: 0.12
Nodes (10): FindOptions, Query, splitList(), Build(), InsightsIn, ProjectCreateIn, ProjectOut, ProjectsOut (+2 more)

### Community 124 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 125 - "LoreRoot"
Cohesion: 0.40
Nodes (4): loreRemote(), LoreRoot(), TestLoreDetector(), writeLoreWorkspace()

### Community 128 - "8. HTTP API and web UI"
Cohesion: 0.33
Nodes (6): 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 288 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **43 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `add`, `hub`, `index.Watcher`, `Index`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `Service`, `badRequest`, `Project`, `server.go`, `.m5Routes`, `Open`, `time.Duration`, `context.Context`, `.routes`, `Running`, `.handler`, `net/http.Request`, `startWithProject`?**
  _High betweenness centrality (0.063) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.059) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Index` connect `Index` to `Service`, `server.go`, `Open`, `Server`, `newFixture`, `Project`, `fixture`, `index.Watcher`, `.Rebuild`, `board.Record`, `Status`, `docs/docs.go`, `time.Duration`, `.check`, `badRequest`, `Running`, `.termSQL`, `add`, `.MovedTo`, `.refreshLocked`, `.project`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._