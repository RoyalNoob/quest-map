# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 163 files · ~189,873 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2123 nodes · 8674 edges · 124 communities (87 shown, 37 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1281 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2536d482`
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
- .New
- Index
- Server
- board.Project
- Open
- errorf
- testing.T
- bridge
- github.com/RoyalNoob/quest-map/internal/board.Actor
- github.com/RoyalNoob/quest-map/internal/board.Project
- index.Watcher
- ParseError
- Board
- claude.go
- Syncer
- newFixture
- app.js
- mcpAgent
- toast
- board.Project
- Task
- .api
- startWithProject
- .KBWrite
- fixture
- wire
- .Rebuild
- New
- .Ledger
- ruleError
- Record
- Task
- kanzo_export.py
- Suite
- fixture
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
- .RefreshAfterWrite
- index.PageRow
- .saveConfig
- suiteNow
- net/http.Request
- time.Time
- hub
- t
- .IngestTranscript
- vcs.Detector
- git
- quest-map user guide
- fixture
- .check
- install.sh script
- .kbRoutes
- .handler
- newer
- web/i18n_test.go
- Running
- plugins/plugins.go
- Info
- headerTransport
- api.js
- .termSQL
- .Locks
- cmdUpdate
- FormatTokens
- lore
- .MovedTo
- lockable
- .apiPutSuiteFile
- api
- slowProvider
- Release
- quest-map
- filter_test.go
- localIndex
- .FindString
- apiError
- gitEnv
- github.com/RoyalNoob/quest-map
- ref

## God Nodes (most connected - your core abstractions)
1. `Server` - 129 edges
2. `Service` - 90 edges
3. `t()` - 83 edges
4. `Index` - 72 edges
5. `Task` - 70 edges
6. `el()` - 55 edges
7. `wire()` - 49 edges
8. `Caller` - 48 edges
9. `api()` - 48 edges
10. `newFixture()` - 47 edges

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

## Communities (124 total, 37 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.14
Nodes (22): cmdInstall(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdReindex(), cmdServe(), printRenumbered() (+14 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.11
Nodes (15): searchTerms(), docOut(), hasTags(), workRoot(), add(), safeShort(), withMessage(), DocOut (+7 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (4): Price, NoArgs, langJSON, milestoneSummary

### Community 9 - ".New"
Cohesion: 0.16
Nodes (16): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), Doer, dur(), join(), line(), spentText() (+8 more)

### Community 10 - "Index"
Cohesion: 0.13
Nodes (8): Index, Link, ParseProblem, pendingEdit, Renumbered, seenMark, containsStr(), truncRunes()

### Community 11 - "Server"
Cohesion: 0.10
Nodes (6): builtinCatalog(), pluginCSP(), portOf(), i18nProblem, pluginList, Server

### Community 12 - "board.Project"
Cohesion: 0.23
Nodes (6): cleanSources(), ParsePage(), Slugify(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug()

### Community 13 - "Open"
Cohesion: 0.09
Nodes (30): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles(), TestBoardConfigDefaultsAndTimezone() (+22 more)

### Community 14 - "errorf"
Cohesion: 0.22
Nodes (10): Claim, agentCheck(), checkAgentMayChange(), notAllowed(), sameClaim(), AdvanceIn, EditIn, NoteIn (+2 more)

### Community 15 - "testing.T"
Cohesion: 0.06
Nodes (59): TestStopWithNoServer(), TestRemoveWithRetry(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard() (+51 more)

### Community 16 - "bridge"
Cohesion: 0.21
Nodes (5): cmdMCP(), Run(), NewSessionID(), bridge, Options

### Community 18 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.14
Nodes (9): lockLines(), orUnknown(), TestLockLines(), capitalize(), LockOut, LockState, NewIn, ShowIn (+1 more)

### Community 21 - "Board"
Cohesion: 0.12
Nodes (12): AgentRules, Board, BoardConfig, TaskDefaults, removeNow(), removeWithRetry(), renameWithRetry(), withRetry() (+4 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "Syncer"
Cohesion: 0.27
Nodes (5): Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (46): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy() (+38 more)

### Community 25 - "app.js"
Cohesion: 0.07
Nodes (46): ALL_TASKS, applyTheme(), boardKey(), closeQuickPick(), DEFAULT_FIELDS, deleteSuiteFile(), fieldMap, FIELDS (+38 more)

### Community 27 - "toast"
Cohesion: 0.11
Nodes (40): applyI18n(), boardFilter(), cap(), chosenLang(), createProject(), deleteProject(), fileFeedback(), knownAssignees() (+32 more)

### Community 28 - "board.Project"
Cohesion: 0.14
Nodes (8): Usage, noteRecordText(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard()

### Community 29 - "Task"
Cohesion: 0.22
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 30 - ".api"
Cohesion: 0.13
Nodes (5): RemoveFile(), ValidKey(), isUserError(), writeJSON(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (38): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+30 more)

### Community 32 - ".KBWrite"
Cohesion: 0.12
Nodes (19): Check(), hasTask(), freshText(), hasPath(), pageOut(), sourceStrings(), Freshness, Caller (+11 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "wire"
Cohesion: 0.16
Nodes (20): boardQuery(), closeDrawer(), drawerAction(), filterTerms(), loadBoard(), myName(), onKey(), onPaste() (+12 more)

### Community 35 - ".Rebuild"
Cohesion: 0.15
Nodes (12): fileInfo, assetName(), deleteTask(), insertActivity(), insertReleases(), insertRepos(), isCanonical(), nullStr() (+4 more)

### Community 36 - "New"
Cohesion: 0.14
Nodes (18): lfsEnv(), Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLFSEnvKeepsCredentialHelper(), TestLockCache() (+10 more)

### Community 37 - ".Ledger"
Cohesion: 0.29
Nodes (7): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI

### Community 39 - "Record"
Cohesion: 0.08
Nodes (27): Spent, Options, Prices, QueueDay, taskStats, appendRecords(), appendRecordsNow(), countsUsage() (+19 more)

### Community 40 - "Task"
Cohesion: 0.07
Nodes (25): Edit, HandEdit, LogEntry, statusRank(), addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline() (+17 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (11): default_key(), existing_repos(), load_tz(), log_line(), main(), _numeric(), parse_time(), rfc3339() (+3 more)

### Community 42 - "Suite"
Cohesion: 0.13
Nodes (10): milestoneJSON, projectJSON, Adapters, Field, Intake, Labels, Pipeline, Suite (+2 more)

### Community 43 - "fixture"
Cohesion: 0.11
Nodes (25): Options, Open(), claimedID(), connect(), fixtureWith(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls() (+17 more)

### Community 44 - "renderBoard"
Cohesion: 0.14
Nodes (31): allFields(), applyView(), blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys() (+23 more)

### Community 45 - "Live"
Cohesion: 0.33
Nodes (3): NameFor(), NewLive(), Registry

### Community 46 - "suite_test.go"
Cohesion: 0.22
Nodes (14): Add(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines(), TestBuiltinGameDev() (+6 more)

### Community 47 - "autostart_other.go"
Cohesion: 0.50
Nodes (7): autostartOff(), autostartOn(), autostartStatus(), systemctl(), systemdQuote(), unitFile(), unitPath()

### Community 48 - ".Files"
Cohesion: 0.32
Nodes (5): unrealResolver, entryName(), fileExists(), findPlugin(), uprojectDir()

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.14
Nodes (13): Doc, Entry, Linked, Set, Target, DocsScan, cutFrontMatter(), isFolderPage() (+5 more)

### Community 52 - "adapter.go"
Cohesion: 0.17
Nodes (10): pathResolver, CheckVCS(), cleanSegments(), AssetResolver, hasDrive(), keys(), LockProviderNamed(), Resolver() (+2 more)

### Community 53 - "boardsync/sync_test.go"
Cohesion: 0.33
Nodes (7): Settings, New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 55 - "time.Duration"
Cohesion: 0.24
Nodes (8): Group, Metrics, row, median(), ratio(), cell(), newRateLimiter(), rateLimiter

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - ".RefreshAfterWrite"
Cohesion: 0.21
Nodes (4): isTaskFileName(), taskFiles(), loadPagesTx(), refreshPageTx()

### Community 59 - "index.PageRow"
Cohesion: 0.18
Nodes (6): Find(), Query, Result, workdir, workdirs, pageJSON

### Community 60 - ".saveConfig"
Cohesion: 0.11
Nodes (8): Milestone, ProjectConfig, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin()

### Community 61 - "suiteNow"
Cohesion: 0.14
Nodes (34): applyNewTemplate(), applyShow(), applyWords(), createTask(), currentView(), customInputs(), customValues(), deleteView() (+26 more)

### Community 62 - "net/http.Request"
Cohesion: 0.21
Nodes (5): badRequest(), cleanList(), decode(), nonNil(), nonNilMap()

### Community 63 - "time.Time"
Cohesion: 0.13
Nodes (16): lockEntry, toExport(), Query, Report, Pipeline, Build(), ParseSince(), InsightsIn (+8 more)

### Community 64 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 65 - "t"
Cohesion: 0.12
Nodes (40): archiveNote(), closeProjectMenu(), column(), createPage(), docURL(), editPage(), el(), fillParts() (+32 more)

### Community 66 - ".IngestTranscript"
Cohesion: 0.10
Nodes (19): errorf(), assistantLine(), TestPartialTranscriptLineWaits(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), scanTranscript() (+11 more)

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 68 - "git"
Cohesion: 0.14
Nodes (12): gitLFS, TestPagesFromTwoCopiesMerge(), Branch(), git(), Revision(), startDetached(), startDetached(), hideWindow() (+4 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.18
Nodes (11): Board, Builds, Docs, Insights, Knowledge, Milestones, Plugins and Reports, Projects and Settings (+3 more)

### Community 70 - "fixture"
Cohesion: 0.31
Nodes (9): LoadPrices(), deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestLoadPricesMissing() (+1 more)

### Community 71 - ".check"
Cohesion: 0.24
Nodes (5): missing(), TestUnder(), under(), checker, diffOut

### Community 73 - ".kbRoutes"
Cohesion: 0.16
Nodes (3): isLoopback(), decodePage(), pageBody

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.17
Nodes (14): cmdStop(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), infoPath(), ReadInfo() (+6 more)

### Community 89 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 90 - "Info"
Cohesion: 0.27
Nodes (9): cmdFeedback(), cmdRestart(), TestEnsureServerNeverStartsATestBinary(), EnsureServer(), Info, Call(), CallJSON(), CallJSONTimeout() (+1 more)

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.11
Nodes (14): Term, token, isKeyword(), Keys(), ParseFields(), searchable(), tokenize(), unquote() (+6 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "FormatTokens"
Cohesion: 0.67
Nodes (3): FormatTokens(), TestFormatTokens(), trimZero()

### Community 97 - "lore"
Cohesion: 0.17
Nodes (11): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+3 more)

### Community 100 - ".MovedTo"
Cohesion: 0.17
Nodes (3): Retargeted, normID(), safeFileName()

### Community 101 - "lockable"
Cohesion: 0.16
Nodes (15): lockCall, cleanLockPath(), cmdError(), hasGitLFS(), hasLockable(), lockable(), parseLFSLocks(), parseLoreLocks() (+7 more)

### Community 102 - ".apiPutSuiteFile"
Cohesion: 0.33
Nodes (5): ContentHash(), suiteFileVersion(), writeSuiteFile(), BuiltinText(), ValidName()

### Community 103 - "api"
Cohesion: 0.16
Nodes (23): api(), connectEvents(), fmtDateTime(), loadLocks(), loadMeta(), loadReleases(), loadSync(), loadTaskDocs() (+15 more)

### Community 105 - "Release"
Cohesion: 0.36
Nodes (3): releasesFile, Release, ReleaseOut

### Community 106 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 107 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 108 - "localIndex"
Cohesion: 0.33
Nodes (6): cmdFind(), localIndex(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 109 - ".FindString"
Cohesion: 0.14
Nodes (7): FindOptions, parseTS(), splitList(), rowOut(), brief, FindIn, TasksOut

### Community 120 - "gitEnv"
Cohesion: 0.67
Nodes (3): gitEnv(), gitRemoteList(), TestGitEnvDropsGitVariables()

### Community 122 - "ref"
Cohesion: 0.67
Nodes (3): ref(), rewrite(), sub()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 279 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **37 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.073) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Server` connect `Server` to `Service`, `server.go`, `Index`, `Open`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `index.Watcher`, `Syncer`, `.api`, `startWithProject`, `time.Duration`, `.projectArg`, `index.PageRow`, `net/http.Request`, `hub`, `.kbRoutes`, `.handler`, `Info`, `lockable`, `.apiPutSuiteFile`, `localIndex`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Should `run` be split into smaller, more focused modules?**
  _Cohesion score 0.14245014245014245 - nodes in this community are weakly interconnected._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._