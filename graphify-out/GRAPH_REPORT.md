# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~201,570 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2218 nodes · 9157 edges · 128 communities (82 shown, 46 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1390 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `175e7d57`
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
- api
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
- wire
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- fixture
- .m5Routes
- Kanzo
- autostart_windows.go
- slowProvider
- badRequest
- WriteFileAtomic
- openTask
- .routes
- filter_test.go
- .Locks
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
- .termSQL
- showDoc
- cmdUpdate
- LoreRoot
- lore
- .kbRoutes
- localIndex
- t
- projectJSON
- ParseFields
- os/exec.Cmd
- .briefMessage
- apiError
- github.com/RoyalNoob/quest-map
- FormatTokens
- lockLines
- boardsync/sync_test.go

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
- `8.5 UI plugins (after v1, M10–M11)` --references--> `link`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/board/ledger.go
- `How work flows` --references--> `agent`  [INFERRED]
  docs/guide.md → internal/mcpproxy/e2e_test.go
- `2. Concepts` --references--> `agent`  [INFERRED]
  GAMEDEV_BOARD_SPEC.md → internal/mcpproxy/e2e_test.go

## Import Cycles
- None detected.

## Communities (128 total, 46 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.19
Nodes (20): cmdInstall(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex(), cmdServe() (+12 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.11
Nodes (14): capitalize(), errorf(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor (+6 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (4): Price, NoArgs, langJSON, milestoneSummary

### Community 9 - "Board"
Cohesion: 0.13
Nodes (8): AgentRules, Board, BoardConfig, dirExists(), loadBoardConfig(), TestTrashProject(), boardZone(), TestBoardZone()

### Community 10 - "adapter/locks_test.go"
Cohesion: 0.17
Nodes (18): LockCache, lockCall, lockEntry, cleanLockPath(), Match(), NewLockCache(), parseLFSLocks(), parseLoreLocks() (+10 more)

### Community 11 - "Index"
Cohesion: 0.06
Nodes (25): fileInfo, Index, ParseProblem, pendingEdit, seenMark, assetName(), containsStr(), deleteTask() (+17 more)

### Community 12 - ".saveConfig"
Cohesion: 0.09
Nodes (13): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames() (+5 more)

### Community 13 - "Info"
Cohesion: 0.14
Nodes (16): cmdStop(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), Info, infoPath() (+8 more)

### Community 14 - "yaml.Node"
Cohesion: 0.22
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 15 - "testBoard"
Cohesion: 0.08
Nodes (48): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+40 more)

### Community 16 - "add"
Cohesion: 0.22
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 17 - "Server"
Cohesion: 0.12
Nodes (5): isLoopback(), builtinCatalog(), isUIAsset(), i18nProblem, Server

### Community 18 - "Caller"
Cohesion: 0.09
Nodes (33): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), Claim, dur(), agentCheck(), checkAgentMayChange(), join() (+25 more)

### Community 19 - "time.Time"
Cohesion: 0.16
Nodes (8): noteRecordText(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard(), must()

### Community 21 - "api"
Cohesion: 0.13
Nodes (38): api(), connectEvents(), createPage(), createProject(), deleteProject(), deleteSuiteFile(), editPage(), guideList() (+30 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "boardsync.Syncer"
Cohesion: 0.23
Nodes (6): Settings, Status, binary(), netState(), New(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.08
Nodes (45): ParseQuery(), splitWords(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile() (+37 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (59): ALL_TASKS, applyTheme(), boardKey(), chosenLang(), cost(), DEFAULT_FIELDS, fieldMap, FIELDS (+51 more)

### Community 27 - "bridge"
Cohesion: 0.21
Nodes (5): cmdMCP(), Run(), NewSessionID(), bridge, Options

### Community 28 - "context.Context"
Cohesion: 0.17
Nodes (13): cmdError(), hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), GitEnv() (+5 more)

### Community 29 - "Task"
Cohesion: 0.09
Nodes (15): LogEntry, Retargeted, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), birthOrigin() (+7 more)

### Community 30 - "net/http.Request"
Cohesion: 0.13
Nodes (6): ValidKey(), isUserError(), pluginCSP(), portOf(), apiFunc, pluginList

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (39): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+31 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (27): Checked, Source, PageQuery, cleanSources(), ParsePage(), globMatch(), MatchFrom(), Check() (+19 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.07
Nodes (40): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles() (+32 more)

### Community 36 - ".DocsShow"
Cohesion: 0.18
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 37 - "entry"
Cohesion: 0.13
Nodes (13): 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, scanTranscript(), entry (+5 more)

### Community 39 - "cmdStats"
Cohesion: 0.16
Nodes (13): cmdExport(), idNum(), parseFlags(), cmdStats(), pickProject(), Group, Query, Report (+5 more)

### Community 40 - "time.Time"
Cohesion: 0.09
Nodes (23): Edit, HandEdit, statusRank(), toExport(), writeMarkdown(), Renumbered, LastWrite(), editList() (+15 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.15
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.18
Nodes (16): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+8 more)

### Community 44 - "wire"
Cohesion: 0.11
Nodes (46): allFields(), applyView(), archiveNote(), closeDrawer(), column(), currentView(), customFields(), deleteView() (+38 more)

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

### Community 52 - "fixture"
Cohesion: 0.29
Nodes (9): note(), ptr(), sharedSession(), TestDecisionDoneReachesTheWaitingTask(), TestDigestIsNotRepeatedNorLostToASibling(), TestHandEditGivesTheSameUpdateAsABoardEdit(), TestPersonEditMidWorkWarnsOnlyThatSubagent(), TestSubagentsSharingASessionGetOnlyTheirTasksUpdates() (+1 more)

### Community 53 - ".m5Routes"
Cohesion: 0.23
Nodes (4): RemoveFile(), ContentHash(), suiteFileVersion(), writeSuiteFile()

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.21
Nodes (7): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), ensureLines(), loadOrigin(), Release, ReleaseOut

### Community 61 - "openTask"
Cohesion: 0.12
Nodes (37): blockedChip(), boardFilter(), boardQuery(), bulkPatch(), cardFor(), cardKey(), customCell(), customInputs() (+29 more)

### Community 62 - ".routes"
Cohesion: 0.19
Nodes (4): cleanList(), defaultsJSON(), nonNil(), nonNilMap()

### Community 63 - "filter_test.go"
Cohesion: 0.17
Nodes (15): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips(), LoadPrices(), deref() (+7 more)

### Community 64 - ".Locks"
Cohesion: 0.27
Nodes (6): Lock, LockProvider, CheckVCS(), keys(), LockProviderNamed(), TestPathResolverAndRegistry()

### Community 65 - "fillDrawer"
Cohesion: 0.18
Nodes (22): applyNewTemplate(), applyShow(), bulkBar(), cellKeys(), createTask(), customValues(), discKey(), discShow() (+14 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.12
Nodes (17): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), testDetector(), TestEmptyResultsExpireSoon() (+9 more)

### Community 68 - "removeWithRetry"
Cohesion: 0.24
Nodes (8): TestRemoveWithRetry(), gated(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry(), writeFileAtomic(), writeFileAtomicNow()

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "time.Duration"
Cohesion: 0.27
Nodes (7): Metrics, row, median(), ratio(), cell(), newRateLimiter(), rateLimiter

### Community 71 - "board.Record"
Cohesion: 0.07
Nodes (27): link, Options, Prices, QueueDay, taskStats, appendRecords(), appendRecordsNow(), countsUsage() (+19 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 84 - ".check"
Cohesion: 0.13
Nodes (12): gitLFS, Branch(), git(), hasTask(), missing(), Revision(), under(), HideWindow() (+4 more)

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.33
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 89 - ".RepoLink"
Cohesion: 0.19
Nodes (6): ProjectCreateIn, ProjectOut, ProjectsOut, RecordReleaseIn, RepoLinkIn, RepoOut

### Community 90 - ".handler"
Cohesion: 0.22
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.12
Nodes (10): Term, FindOptions, Keys(), ftsQuery(), globToLike(), likeEscape(), parseTS(), splitList() (+2 more)

### Community 94 - "showDoc"
Cohesion: 0.29
Nodes (8): docURL(), drawGraph(), graphBox(), joinPath(), renderMarkdown(), renderPreview(), showDoc(), svgEl()

### Community 95 - "cmdUpdate"
Cohesion: 0.16
Nodes (16): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestNewer(), TestUpdateCheck(), assetName(), cmdUpdate(), currentVersion() (+8 more)

### Community 96 - "LoreRoot"
Cohesion: 0.40
Nodes (4): loreRemote(), LoreRoot(), TestLoreDetector(), writeLoreWorkspace()

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 101 - "localIndex"
Cohesion: 0.40
Nodes (5): localIndex(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 103 - "t"
Cohesion: 0.11
Nodes (44): applyI18n(), applyWords(), cap(), closeProjectMenu(), closeQuickPick(), el(), fileFeedback(), fillParts() (+36 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 124 - "FormatTokens"
Cohesion: 0.67
Nodes (3): FormatTokens(), TestFormatTokens(), trimZero()

### Community 125 - "lockLines"
Cohesion: 0.67
Nodes (3): lockLines(), orUnknown(), TestLockLines()

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.73
Nodes (5): clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 293 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **46 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `Service`, `server.go`, `adapter/locks_test.go`, `Index`, `Info`, `add`, `Caller`, `boardsync.Syncer`, `context.Context`, `net/http.Request`, `startWithProject`, `Project`, `Start`, `.m5Routes`, `.FindString`, `badRequest`, `.routes`, `time.Duration`, `hub`, `.handler`, `.kbRoutes`, `localIndex`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `Start`, `.DocsShow`, `server.go`, `Board`, `time.Time`, `add`, `Server`, `Caller`, `workdirs`, `fixture`, `.FindString`, `.RepoLink`, `.handler`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `Start`, `mcpAgent`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._