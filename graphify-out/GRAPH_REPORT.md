# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~201,384 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2216 nodes · 9157 edges · 125 communities (81 shown, 44 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1390 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a7f0a53e`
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
- Board
- index.Watcher
- Index
- .saveConfig
- time.Time
- yaml.Node
- testBoard
- add
- Server
- Caller
- time.Time
- ParseError
- api
- claude.go
- context.Context
- newFixture
- app.js
- agent
- github.com/RoyalNoob/quest-map/internal/board.Project
- .Rebuild
- DiffHandEdit
- net/http.Request
- startWithProject
- Project
- fixture
- Start
- removeWithRetry
- .DocsShow
- entry
- ruleError
- board.Record
- Status
- kanzo_export.py
- Suite
- fixture
- wire
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- .RefreshAfterWrite
- .m5Routes
- Kanzo
- .FindString
- autostart_windows.go
- git
- badRequest
- WriteFileAtomic
- openTask
- .routes
- filter_test.go
- New
- fillDrawer
- plugins/plugins.go
- vcs.Detector
- .handler
- quest-map user guide
- quest-map
- board.Record
- install.sh script
- Resolver
- .lockState
- .check
- web/i18n_test.go
- hub
- .RepoLink
- .handler
- headerTransport
- api.js
- .termSQL
- showDoc
- cmdUpdate
- LoreRoot
- lore
- 8. HTTP API and web UI
- t
- ParseFields
- os/exec.Cmd
- ParseQuery
- apiError
- github.com/RoyalNoob/quest-map
- load_tz
- boardsync/sync_test.go

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 94 edges
4. `Project` - 75 edges
5. `Task` - 70 edges
6. `Index` - 67 edges
7. `el()` - 62 edges
8. `wire()` - 54 edges
9. `api()` - 53 edges
10. `Caller` - 52 edges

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
Cohesion: 0.17
Nodes (12): 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 5. VCS detection, 6. MCP interface, 7. Filter language (+4 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.05
Nodes (55): cmdInstall(), cmdMCP(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex() (+47 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.14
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
Cohesion: 0.13
Nodes (7): AgentRules, Board, BoardConfig, renameWithRetry(), dirExists(), loadBoardConfig(), TestTrashProject()

### Community 11 - "Index"
Cohesion: 0.11
Nodes (7): Index, ParseProblem, pendingEdit, Renumbered, seenMark, containsStr(), truncRunes()

### Community 12 - ".saveConfig"
Cohesion: 0.10
Nodes (7): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), milestoneJSON, projectJSON

### Community 13 - "time.Time"
Cohesion: 0.12
Nodes (17): toExport(), newID(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), Pipeline, parseTS(), ParseSince(), TestParseSince() (+9 more)

### Community 14 - "yaml.Node"
Cohesion: 0.11
Nodes (18): field, IsCustomKey(), CheckVersion(), customNode(), flowMap(), Task, isEmptyNode(), KnownKeys() (+10 more)

### Community 15 - "testBoard"
Cohesion: 0.07
Nodes (56): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+48 more)

### Community 16 - "add"
Cohesion: 0.20
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 17 - "Server"
Cohesion: 0.11
Nodes (7): builtinCatalog(), decodePage(), i18nProblem, IntakeSettings, pageBody, Server, Settings

### Community 18 - "Caller"
Cohesion: 0.10
Nodes (27): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), Claim, splitList(), dur(), agentCheck(), checkAgentMayChange() (+19 more)

### Community 19 - "time.Time"
Cohesion: 0.13
Nodes (10): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard() (+2 more)

### Community 21 - "api"
Cohesion: 0.13
Nodes (38): api(), connectEvents(), createPage(), createProject(), deleteProject(), deleteSuiteFile(), editPage(), guideList() (+30 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "context.Context"
Cohesion: 0.05
Nodes (42): countingProvider, gitLFS, Lock, LockCache, lockCall, lockEntry, LockProvider, slowProvider (+34 more)

### Community 24 - "newFixture"
Cohesion: 0.08
Nodes (44): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+36 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (59): ALL_TASKS, applyTheme(), boardKey(), chosenLang(), cost(), DEFAULT_FIELDS, fieldMap, FIELDS (+51 more)

### Community 26 - "agent"
Cohesion: 0.13
Nodes (11): How work flows, 2. Concepts, 3.1 Layout, 3.2 Task file, 3.3 Index (SQLite, derived), 3.4 One writer: the server, 3.5 Syncing a board between machines, 3.6 Activity: usage and status changes (+3 more)

### Community 27 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.17
Nodes (8): capitalize(), errorf(), AdvanceIn, EditIn, NewIn, NoteIn, ReleaseIn, UsageArgs

### Community 28 - ".Rebuild"
Cohesion: 0.18
Nodes (10): assetName(), deleteTask(), effectivePriority(), insertActivity(), insertReleases(), insertRepos(), nullStr(), ts() (+2 more)

### Community 29 - "DiffHandEdit"
Cohesion: 0.25
Nodes (7): LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), parseLog()

### Community 30 - "net/http.Request"
Cohesion: 0.12
Nodes (7): ValidKey(), isUserError(), pluginCSP(), portOf(), writeJSON(), apiFunc, pluginList

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (39): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+31 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (28): Checked, Project, Source, PageQuery, cleanSources(), ParsePage(), globMatch(), MatchFrom() (+20 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.07
Nodes (37): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), deref(), f() (+29 more)

### Community 35 - "removeWithRetry"
Cohesion: 0.13
Nodes (7): Retargeted, TestRemoveWithRetry(), removeNow(), removeWithRetry(), withRetry(), normID(), safeFileName()

### Community 36 - ".DocsShow"
Cohesion: 0.18
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 37 - "entry"
Cohesion: 0.24
Nodes (7): TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine, transcriptUsage

### Community 39 - "board.Record"
Cohesion: 0.13
Nodes (8): link, 8.5 UI plugins (after v1, M10–M11), countsUsage(), measuredSessions(), SumUsage(), sumUsage(), resolveOwner(), TestSpentUsesSessionWideMeasuredSet()

### Community 40 - "Status"
Cohesion: 0.14
Nodes (12): Edit, HandEdit, statusRank(), editList(), CleanCustom(), CleanName(), CleanNames(), Doer (+4 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (12): default_key(), log_line(), main(), ref(), rewrite(), sub(), _numeric(), parse_time() (+4 more)

### Community 42 - "Suite"
Cohesion: 0.15
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "fixture"
Cohesion: 0.12
Nodes (25): Options, Open(), claimedID(), connect(), fixtureWith(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls() (+17 more)

### Community 44 - "wire"
Cohesion: 0.11
Nodes (46): allFields(), applyView(), archiveNote(), closeDrawer(), column(), currentView(), customFields(), deleteView() (+38 more)

### Community 46 - "suite_test.go"
Cohesion: 0.19
Nodes (16): Add(), BuiltinText(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines() (+8 more)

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

### Community 52 - ".RefreshAfterWrite"
Cohesion: 0.27
Nodes (7): fileInfo, isCanonical(), isTaskFileName(), pickKeeper(), readFileRetry(), readTaskFile(), taskFiles()

### Community 53 - ".m5Routes"
Cohesion: 0.23
Nodes (4): RemoveFile(), ContentHash(), suiteFileVersion(), writeSuiteFile()

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - "git"
Cohesion: 0.23
Nodes (11): Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug(), Branch(), git(), Revision() (+3 more)

### Community 60 - "WriteFileAtomic"
Cohesion: 0.17
Nodes (9): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin(), Release (+1 more)

### Community 61 - "openTask"
Cohesion: 0.12
Nodes (37): blockedChip(), boardFilter(), boardQuery(), bulkPatch(), cardFor(), cardKey(), customCell(), customInputs() (+29 more)

### Community 62 - ".routes"
Cohesion: 0.15
Nodes (6): boardZone(), cleanList(), nonNil(), nonNilMap(), TestBoardZone(), isLoopback()

### Community 63 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 64 - "New"
Cohesion: 0.28
Nodes (8): newBareFixture(), TestLoreServerEndToEnd(), TestLoreWorkspacePicksProject(), TestShowLockedAssetLFS(), New(), NewLive(), NewDetector(), TestRealGitRepo()

### Community 65 - "fillDrawer"
Cohesion: 0.18
Nodes (22): applyNewTemplate(), applyShow(), bulkBar(), cellKeys(), createTask(), customValues(), discKey(), discShow() (+14 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.21
Nodes (8): defaultPort(), dirKey(), isWindowsPath(), splitPort(), isLoreScheme(), NormalizeLore(), TestNormalizeLore(), cached

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 71 - "board.Record"
Cohesion: 0.08
Nodes (31): Group, Metrics, Options, Prices, Query, QueueDay, Report, row (+23 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 82 - ".lockState"
Cohesion: 0.14
Nodes (9): lockLines(), orUnknown(), TestLockLines(), brief, LockOut, LockState, TaskDetail, workdir (+1 more)

### Community 84 - ".check"
Cohesion: 0.24
Nodes (5): hasTask(), missing(), under(), checker, diffOut

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 89 - ".RepoLink"
Cohesion: 0.25
Nodes (5): ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.18
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 94 - "showDoc"
Cohesion: 0.29
Nodes (8): docURL(), drawGraph(), graphBox(), joinPath(), renderMarkdown(), renderPreview(), showDoc(), svgEl()

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "LoreRoot"
Cohesion: 0.40
Nodes (4): loreRemote(), LoreRoot(), TestLoreDetector(), writeLoreWorkspace()

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 100 - "8. HTTP API and web UI"
Cohesion: 0.40
Nodes (5): 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8. HTTP API and web UI

### Community 103 - "t"
Cohesion: 0.11
Nodes (44): applyI18n(), applyWords(), cap(), closeProjectMenu(), closeQuickPick(), el(), fileFeedback(), fillParts() (+36 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 109 - "ParseQuery"
Cohesion: 0.29
Nodes (6): ParseQuery(), splitWords(), TestParseQuery(), TestUnder(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 291 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **44 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `io.Writer`, `Service`, `server.go`, `index.Watcher`, `Index`, `add`, `context.Context`, `net/http.Request`, `startWithProject`, `Project`, `Start`, `.m5Routes`, `.FindString`, `badRequest`, `.routes`, `.handler`, `board.Record`, `hub`, `.handler`?**
  _High betweenness centrality (0.069) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `agent` to `quest-map – Spec & Plan`, `server.go`, `Start`?**
  _High betweenness centrality (0.058) - this node is a cross-community bridge._
- **Should `io.Writer` be split into smaller, more focused modules?**
  _Cohesion score 0.05403508771929825 - nodes in this community are weakly interconnected._
- **Why does `6. MCP interface` connect `quest-map – Spec & Plan` to `agent`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._