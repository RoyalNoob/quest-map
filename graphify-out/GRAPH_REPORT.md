# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~200,441 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2205 nodes · 9122 edges · 127 communities (84 shown, 43 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1393 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5825293a`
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
- yaml.Node
- net/http.Request
- startWithProject
- Project
- fixture
- quest-map
- Index
- NewLockCache
- time.Time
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
- .Files
- quest-map
- docs/docs.go
- github.com/RoyalNoob/quest-map/internal/board.Project
- boardsync/sync_test.go
- Kanzo
- time.Duration
- autostart_windows.go
- .check
- badRequest
- WriteFileAtomic
- suiteNow
- .routes
- ParseFields
- hub
- t
- plugins/plugins.go
- vcs.Detector
- github.com/RoyalNoob/quest-map/internal/board.Actor
- quest-map user guide
- cmdStats
- fixture
- install.sh script
- workdirs
- newer
- web/i18n_test.go
- Running
- Running
- .handler
- headerTransport
- api.js
- .termSQL
- testDetector
- cmdUpdate
- localIndex
- lore
- .MovedTo
- lockable
- api
- slowProvider
- load_tz
- os/exec.Cmd
- .project
- apiError
- github.com/RoyalNoob/quest-map
- ParseQuery
- LoreRoot

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 92 edges
4. `Project` - 71 edges
5. `Task` - 70 edges
6. `Index` - 67 edges
7. `el()` - 61 edges
8. `api()` - 52 edges
9. `wire()` - 52 edges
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

## Communities (127 total, 43 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.22
Nodes (18): cmdInstall(), cmdMCP(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex(), cmdServe() (+10 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.11
Nodes (14): Claim, sameClaim(), safeShort(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles() (+6 more)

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
Cohesion: 0.12
Nodes (10): AgentRules, Board, BoardConfig, LogEntry, TaskDefaults, dirExists(), loadBoardConfig(), markerIndex() (+2 more)

### Community 10 - ".DocsShow"
Cohesion: 0.15
Nodes (10): searchTerms(), docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut (+2 more)

### Community 11 - ".m5Routes"
Cohesion: 0.27
Nodes (3): ContentHash(), suiteFileVersion(), writeSuiteFile()

### Community 12 - ".saveConfig"
Cohesion: 0.09
Nodes (12): Guide, KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), Slugify(), TestPagesFromTwoCopiesMerge() (+4 more)

### Community 13 - "Open"
Cohesion: 0.07
Nodes (39): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), Open() (+31 more)

### Community 14 - "Service"
Cohesion: 0.14
Nodes (20): ParseDuration(), TestFormatAndParseDuration(), agentCheck(), checkAgentMayChange(), errorf(), join(), notAllowed(), add() (+12 more)

### Community 15 - "testing.T"
Cohesion: 0.09
Nodes (47): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+39 more)

### Community 16 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 17 - "Server"
Cohesion: 0.14
Nodes (4): builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - ".Show"
Cohesion: 0.11
Nodes (15): FindOptions, splitList(), line(), rowOut(), spentText(), taskOut(), brief, ClaimIn (+7 more)

### Community 19 - "Lock"
Cohesion: 0.28
Nodes (8): LockCache, lockCall, lockEntry, cleanLockPath(), parseLFSLocks(), parseLoreLocks(), TestParseLFSLocks(), TestParseLoreLocks()

### Community 21 - "api"
Cohesion: 0.15
Nodes (39): api(), cap(), connectEvents(), createProject(), createTask(), deleteProject(), drawerAction(), fileFeedback() (+31 more)

### Community 22 - "claude.go"
Cohesion: 0.21
Nodes (11): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallKeepsLargeNumbersAndPassesBoard() (+3 more)

### Community 23 - "Syncer"
Cohesion: 0.21
Nodes (7): Settings, Status, LastWrite(), binary(), netState(), New(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (52): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+44 more)

### Community 25 - "app.js"
Cohesion: 0.06
Nodes (47): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS, fieldMap (+39 more)

### Community 27 - "toast"
Cohesion: 0.14
Nodes (27): boardFilter(), boardQuery(), knownAssignees(), loadMeta(), loadPlugins(), main(), mountPlugin(), myName() (+19 more)

### Community 28 - ".commitLocked"
Cohesion: 0.13
Nodes (11): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), TestRemoveWithRetry(), removeWithRetry(), firstRun(), laterRun() (+3 more)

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
Cohesion: 0.08
Nodes (28): Checked, Project, Source, FormatDuration(), cleanSources(), ParsePage(), ValidSlug(), dur() (+20 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 35 - "Index"
Cohesion: 0.06
Nodes (24): fileInfo, Index, ParseProblem, pendingEdit, seenMark, assetName(), containsStr(), deleteTask() (+16 more)

### Community 36 - "NewLockCache"
Cohesion: 0.28
Nodes (9): Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+1 more)

### Community 37 - "time.Time"
Cohesion: 0.09
Nodes (24): toExport(), newID(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), Pipeline, parseTS(), ParseSince(), TestParseSince() (+16 more)

### Community 39 - "board.Record"
Cohesion: 0.10
Nodes (18): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, appendRecords() (+10 more)

### Community 40 - "Status"
Cohesion: 0.10
Nodes (17): Edit, HandEdit, statusRank(), addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom() (+9 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (12): default_key(), log_line(), main(), ref(), rewrite(), sub(), _numeric(), parse_time() (+4 more)

### Community 42 - "Suite"
Cohesion: 0.15
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.20
Nodes (15): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+7 more)

### Community 44 - "renderBoard"
Cohesion: 0.10
Nodes (42): allFields(), applyView(), blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys() (+34 more)

### Community 46 - "suite_test.go"
Cohesion: 0.19
Nodes (16): Add(), BuiltinText(), Check(), IsBuiltin(), Load(), TestAdd(), TestBadSuiteFiles(), TestBoardFileExtendsAndDefines() (+8 more)

### Community 47 - "autostart_other.go"
Cohesion: 0.50
Nodes (7): autostartOff(), autostartOn(), autostartStatus(), systemctl(), systemdQuote(), unitFile(), unitPath()

### Community 48 - ".Files"
Cohesion: 0.10
Nodes (17): Lock, LockProvider, pathResolver, unrealResolver, CheckVCS(), cleanSegments(), entryName(), fileExists() (+9 more)

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.10
Nodes (13): Doc, cutFrontMatter(), isFolderPage(), links(), NewSet(), Parse(), stripCode(), TestParse() (+5 more)

### Community 52 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.16
Nodes (7): lockLines(), orUnknown(), TestLockLines(), workRoot(), capitalize(), LockOut, LockState

### Community 53 - "boardsync/sync_test.go"
Cohesion: 0.73
Nodes (5): clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 55 - "time.Duration"
Cohesion: 0.11
Nodes (20): Group, Metrics, Options, Prices, QueueDay, Report, row, taskStats (+12 more)

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - ".check"
Cohesion: 0.12
Nodes (13): gitLFS, Branch(), git(), missing(), Revision(), TestUnder(), under(), TestVisionItemsFromTwoCopiesMerge() (+5 more)

### Community 58 - "badRequest"
Cohesion: 0.18
Nodes (4): badRequest(), decode(), decodePage(), pageBody

### Community 60 - "WriteFileAtomic"
Cohesion: 0.13
Nodes (12): releasesFile, TestWriteFileAtomic(), removeNow(), renameWithRetry(), withRetry(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow() (+4 more)

### Community 61 - "suiteNow"
Cohesion: 0.12
Nodes (30): applyNewTemplate(), applyShow(), applyWords(), currentView(), customInputs(), customValues(), deleteView(), discKey() (+22 more)

### Community 62 - ".routes"
Cohesion: 0.19
Nodes (5): boardZone(), cleanList(), nonNil(), nonNilMap(), TestBoardZone()

### Community 63 - "ParseFields"
Cohesion: 0.15
Nodes (14): token, isKeyword(), Parse(), ParseFields(), searchable(), TestParse(), TestParseEdgeCases(), TestParseEmpty() (+6 more)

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

### Community 68 - "github.com/RoyalNoob/quest-map/internal/board.Actor"
Cohesion: 0.22
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "cmdStats"
Cohesion: 0.20
Nodes (9): cmdExport(), idNum(), parseFlags(), writeMarkdown(), cmdStats(), pickProject(), count(), usd() (+1 more)

### Community 71 - "fixture"
Cohesion: 0.31
Nodes (9): LoadPrices(), deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestLoadPricesMissing() (+1 more)

### Community 82 - "workdirs"
Cohesion: 0.29
Nodes (5): PageQuery, Find(), Query, workdir, workdirs

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.20
Nodes (13): lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), infoPath(), ReadInfo(), removeInfo() (+5 more)

### Community 89 - "Running"
Cohesion: 0.24
Nodes (9): cmdUsageHook(), TestEnsureServerNeverStartsATestBinary(), EnsureServer(), Info, Call(), CallJSON(), CallJSONTimeout(), Running() (+1 more)

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.18
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 94 - "testDetector"
Cohesion: 0.22
Nodes (9): sshHostname(), TestAliasRejectsUnsafeHosts(), testDetector(), TestEmptyResultsExpireSoon(), TestKeysOrderAndCache(), TestNormalizeGit(), TestNormalizeGitPortsBySchema(), TestNormalizeKey() (+1 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "localIndex"
Cohesion: 0.40
Nodes (5): localIndex(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 100 - ".MovedTo"
Cohesion: 0.10
Nodes (6): Retargeted, normID(), birthOrigin(), safeFileName(), CheckVersion(), Task

### Community 101 - "lockable"
Cohesion: 0.16
Nodes (14): cmdError(), hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), TestLockableNested() (+6 more)

### Community 103 - "api"
Cohesion: 0.15
Nodes (28): createPage(), docURL(), drawGraph(), editPage(), el(), fmtDateTime(), folderGraphBar(), freshBadge() (+20 more)

### Community 107 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 109 - ".project"
Cohesion: 0.17
Nodes (8): Query, Build(), InsightsIn, ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 124 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 125 - "LoreRoot"
Cohesion: 0.40
Nodes (4): loreRemote(), LoreRoot(), TestLoreDetector(), writeLoreWorkspace()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 288 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **43 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `Service`, `server.go`, `.m5Routes`, `Open`, `Service`, `Lock`, `Syncer`, `net/http.Request`, `startWithProject`, `Project`, `Index`, `time.Duration`, `badRequest`, `.routes`, `hub`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `.Projects`, `Running`, `.handler`, `localIndex`, `lockable`?**
  _High betweenness centrality (0.063) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `time.Time`, `server.go`, `Board`, `.DocsShow`, `.Projects`, `Open`, `Service`, `.project`, `Server`, `workdirs`, `.Show`, `github.com/RoyalNoob/quest-map/internal/board.Project`, `newFixture`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._