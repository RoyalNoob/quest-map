# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 166 files · ~194,226 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2161 nodes · 8918 edges · 124 communities (79 shown, 45 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1352 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `28df89d3`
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
- ParseFields
- Server
- Slugify
- Open
- github.com/RoyalNoob/quest-map/internal/board.Project
- testing.T
- bridge
- github.com/RoyalNoob/quest-map/internal/board.Actor
- .lockState
- ParseQuery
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
- Project
- fixture
- load_tz
- Index
- NewLockCache
- .SetSettings
- ruleError
- Record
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
- .WriteText
- badRequest
- .saveConfig
- suiteNow
- net/http.Request
- .MCPServer
- hub
- t
- entry
- vcs.Detector
- git
- quest-map user guide
- Compute
- Lock
- install.sh script
- .kbRoutes
- .handler
- newer
- web/i18n_test.go
- Running
- plugins/plugins.go
- headerTransport
- api.js
- .termSQL
- .Locks
- cmdUpdate
- FormatTokens
- lore
- .MovedTo
- lockable
- api
- slowProvider
- Release
- quest-map
- filter_test.go
- .FindString
- apiError
- github.com/RoyalNoob/quest-map

## God Nodes (most connected - your core abstractions)
1. `Server` - 132 edges
2. `Service` - 97 edges
3. `t()` - 84 edges
4. `Task` - 70 edges
5. `Project` - 69 edges
6. `Index` - 67 edges
7. `el()` - 56 edges
8. `Caller` - 51 edges
9. `api()` - 49 edges
10. `wire()` - 49 edges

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

## Communities (124 total, 45 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.18
Nodes (21): cmdInstall(), cmdMCP(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex(), cmdServe() (+13 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.09
Nodes (20): searchTerms(), docOut(), hasTags(), safeShort(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey() (+12 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.15
Nodes (4): Price, NoArgs, langJSON, milestoneSummary

### Community 9 - ".New"
Cohesion: 0.10
Nodes (18): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), splitList(), dur(), line(), rowOut(), spentText() (+10 more)

### Community 10 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 11 - "Server"
Cohesion: 0.16
Nodes (3): builtinCatalog(), i18nProblem, Server

### Community 12 - "Slugify"
Cohesion: 0.23
Nodes (8): Guide, KBConfig, ProjectConfig, Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug()

### Community 13 - "Open"
Cohesion: 0.07
Nodes (39): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), Open() (+31 more)

### Community 14 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.15
Nodes (15): Claim, agentCheck(), checkAgentMayChange(), errorf(), notAllowed(), sameClaim(), AdvanceIn, Caller (+7 more)

### Community 15 - "testing.T"
Cohesion: 0.08
Nodes (53): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+45 more)

### Community 16 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 17 - "github.com/RoyalNoob/quest-map/internal/board.Actor"
Cohesion: 0.22
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 18 - ".lockState"
Cohesion: 0.18
Nodes (8): lockLines(), orUnknown(), TestLockLines(), workRoot(), LockOut, LockState, workdir, workdirs

### Community 19 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 21 - "Board"
Cohesion: 0.09
Nodes (20): AgentRules, Board, BoardConfig, LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline() (+12 more)

### Community 22 - "claude.go"
Cohesion: 0.21
Nodes (11): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallKeepsLargeNumbersAndPassesBoard() (+3 more)

### Community 23 - "Syncer"
Cohesion: 0.30
Nodes (5): Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (51): Branch(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), setGuides() (+43 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (54): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), cap(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS (+46 more)

### Community 27 - "toast"
Cohesion: 0.13
Nodes (36): boardFilter(), boardQuery(), createProject(), deleteProject(), fillProjectLists(), knownAssignees(), loadBoard(), loadPlugins() (+28 more)

### Community 28 - "board.Project"
Cohesion: 0.14
Nodes (11): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), TestRemoveWithRetry(), removeWithRetry(), firstRun(), laterRun() (+3 more)

### Community 29 - "Task"
Cohesion: 0.11
Nodes (16): field, Retargeted, birthOrigin(), CheckVersion(), customNode(), flowMap(), Task, isEmptyNode() (+8 more)

### Community 30 - ".api"
Cohesion: 0.15
Nodes (5): ValidKey(), isUserError(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (38): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+30 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (31): Checked, Page, PageEdit, Project, Source, PageQuery, PageRow, cleanSources() (+23 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 35 - "Index"
Cohesion: 0.06
Nodes (26): fileInfo, Index, Link, ParseProblem, pendingEdit, seenMark, assetName(), containsStr() (+18 more)

### Community 36 - "NewLockCache"
Cohesion: 0.24
Nodes (10): Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+2 more)

### Community 39 - "Record"
Cohesion: 0.13
Nodes (12): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), SumUsage(), sumUsage(), gated(), resolveOwner() (+4 more)

### Community 40 - "time.Time"
Cohesion: 0.08
Nodes (27): Edit, HandEdit, TaskDefaults, cmdExport(), idNum(), statusRank(), toExport(), writeMarkdown() (+19 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (12): default_key(), log_line(), main(), ref(), rewrite(), sub(), _numeric(), parse_time() (+4 more)

### Community 42 - "Suite"
Cohesion: 0.14
Nodes (10): milestoneJSON, projectJSON, Adapters, Field, Intake, Labels, Pipeline, Suite (+2 more)

### Community 43 - "connect"
Cohesion: 0.20
Nodes (15): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+7 more)

### Community 44 - "renderBoard"
Cohesion: 0.10
Nodes (44): allFields(), applyView(), blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys() (+36 more)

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
Cohesion: 0.14
Nodes (13): Doc, Entry, Linked, Set, Target, DocsScan, cutFrontMatter(), isFolderPage() (+5 more)

### Community 52 - "adapter.go"
Cohesion: 0.24
Nodes (7): CheckVCS(), AssetResolver, keys(), LockProviderNamed(), Resolver(), TestPathResolverAndRegistry(), TestUnrealResolver()

### Community 53 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 55 - "time.Duration"
Cohesion: 0.15
Nodes (11): Metrics, row, median(), ratio(), cell(), newRateLimiter(), LoadSettings(), TestLoadSettings() (+3 more)

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - ".WriteText"
Cohesion: 0.50
Nodes (3): count(), usd(), usdp()

### Community 58 - "badRequest"
Cohesion: 0.17
Nodes (6): RemoveFile(), ContentHash(), badRequest(), decode(), suiteFileVersion(), writeSuiteFile()

### Community 60 - ".saveConfig"
Cohesion: 0.11
Nodes (10): Milestone, TestWriteFileAtomic(), removeNow(), renameWithRetry(), withRetry(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow() (+2 more)

### Community 61 - "suiteNow"
Cohesion: 0.11
Nodes (39): applyNewTemplate(), applyShow(), applyWords(), closeDrawer(), createTask(), customInputs(), customValues(), discKey() (+31 more)

### Community 62 - "net/http.Request"
Cohesion: 0.22
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - ".MCPServer"
Cohesion: 0.09
Nodes (15): CleanCustom(), CleanName(), CleanNames(), capitalize(), join(), add(), withMessage(), FindIn (+7 more)

### Community 64 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 65 - "t"
Cohesion: 0.17
Nodes (24): archiveNote(), closeProjectMenu(), deleteSuiteFile(), fillParts(), fmtDuration(), loadSuiteFile(), med(), openDeleteProject() (+16 more)

### Community 66 - "entry"
Cohesion: 0.12
Nodes (15): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, TestPartialTranscriptLineWaits() (+7 more)

### Community 67 - "vcs.Detector"
Cohesion: 0.16
Nodes (11): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), validSSHHost(), isLoreScheme() (+3 more)

### Community 68 - "git"
Cohesion: 0.10
Nodes (16): gitLFS, git(), hasTask(), missing(), Revision(), TestUnder(), under(), startDetached() (+8 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "Compute"
Cohesion: 0.12
Nodes (25): Group, Options, Prices, Query, QueueDay, Report, taskStats, analyze() (+17 more)

### Community 73 - ".kbRoutes"
Cohesion: 0.18
Nodes (3): isLoopback(), decodePage(), pageBody

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.14
Nodes (20): cmdUsageHook(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), TestEnsureServerNeverStartsATestBinary(), EnsureServer(), AcquireLock() (+12 more)

### Community 89 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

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

### Community 96 - "FormatTokens"
Cohesion: 0.67
Nodes (3): FormatTokens(), TestFormatTokens(), trimZero()

### Community 97 - "lore"
Cohesion: 0.17
Nodes (11): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+3 more)

### Community 101 - "lockable"
Cohesion: 0.11
Nodes (20): lockCall, lockEntry, cleanLockPath(), cmdError(), hasGitLFS(), hasLockable(), lfsEnv(), lockable() (+12 more)

### Community 103 - "api"
Cohesion: 0.15
Nodes (38): api(), connectEvents(), createPage(), drawerAction(), editPage(), el(), fileFeedback(), fmtDateTime() (+30 more)

### Community 105 - "Release"
Cohesion: 0.36
Nodes (3): releasesFile, Release, ReleaseOut

### Community 106 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 107 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 109 - ".FindString"
Cohesion: 0.18
Nodes (3): FindOptions, index_FindAll(), pluginList

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 286 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **45 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `Service`, `server.go`, `Open`, `github.com/RoyalNoob/quest-map/internal/board.Project`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `Syncer`, `.api`, `startWithProject`, `Project`, `Index`, `time.Duration`, `badRequest`, `net/http.Request`, `.MCPServer`, `hub`, `.kbRoutes`, `.handler`, `Running`, `.FindString`?**
  _High betweenness centrality (0.068) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.066) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `server.go`, `time.Time`, `.New`, `Server`, `Open`, `github.com/RoyalNoob/quest-map/internal/board.Project`, `.FindString`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `.lockState`, `Board`, `newFixture`, `.MCPServer`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._