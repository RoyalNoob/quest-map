# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 167 files · ~195,863 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2173 nodes · 8969 edges · 124 communities (82 shown, 42 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1369 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2c98d422`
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
- .DocsShow
- .catalog
- .saveConfig
- Open
- Caller
- testing.T
- bridge
- github.com/RoyalNoob/quest-map/internal/board.Actor
- github.com/RoyalNoob/quest-map/internal/board.Project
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
- Find
- Index
- NewLockCache
- add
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
- DiffHandEdit
- badRequest
- WriteFileAtomic
- suiteNow
- net/http.Request
- .RepoLink
- hub
- t
- entry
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
- plugins/plugins.go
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
- ref
- filter_test.go
- .FindString
- apiError
- github.com/RoyalNoob/quest-map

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

## Communities (124 total, 42 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.15
Nodes (27): cmdInstall(), cmdMCP(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex() (+19 more)

### Community 3 - "main.mjs"
Cohesion: 0.07
Nodes (61): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+53 more)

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
Cohesion: 0.21
Nodes (31): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+23 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (6): FormatTokens(), TestFormatTokens(), trimZero(), NoArgs, langJSON, milestoneSummary

### Community 9 - ".New"
Cohesion: 0.13
Nodes (11): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), dur(), rowOut(), brief, ClaimOut, SpentOut (+3 more)

### Community 10 - ".DocsShow"
Cohesion: 0.22
Nodes (8): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocShowOut, DocsPlace, DocsShowIn

### Community 12 - ".saveConfig"
Cohesion: 0.11
Nodes (8): Guide, KBConfig, Milestone, ProjectConfig, CleanRepoPath(), CleanCustom(), CleanName(), CleanNames()

### Community 13 - "Open"
Cohesion: 0.06
Nodes (42): TestExport(), TestShutdownNeedsTheToken(), Options, TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), Open() (+34 more)

### Community 14 - "Caller"
Cohesion: 0.14
Nodes (23): Claim, agentCheck(), checkAgentMayChange(), join(), line(), notAllowed(), sameClaim(), spentText() (+15 more)

### Community 15 - "testing.T"
Cohesion: 0.09
Nodes (46): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+38 more)

### Community 16 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 17 - "github.com/RoyalNoob/quest-map/internal/board.Actor"
Cohesion: 0.22
Nodes (3): errString(), writeJSON(), FeedbackIn

### Community 18 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.18
Nodes (7): lockLines(), orUnknown(), TestLockLines(), capitalize(), errorf(), LockOut, LockState

### Community 19 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 21 - "Board"
Cohesion: 0.17
Nodes (7): AgentRules, Board, BoardConfig, TaskDefaults, loadBoardConfig(), boardZone(), TestBoardZone()

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "Syncer"
Cohesion: 0.25
Nodes (5): Settings, Status, binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.08
Nodes (42): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), setGuides(), TestGuidesDoneWhen() (+34 more)

### Community 25 - "app.js"
Cohesion: 0.06
Nodes (51): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), cap(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS (+43 more)

### Community 27 - "toast"
Cohesion: 0.13
Nodes (34): boardFilter(), boardQuery(), createProject(), fillProjectLists(), filterTerms(), knownAssignees(), loadBoard(), loadPlugins() (+26 more)

### Community 28 - "board.Project"
Cohesion: 0.15
Nodes (8): noteRecordText(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard(), must()

### Community 29 - "Task"
Cohesion: 0.09
Nodes (20): field, Retargeted, birthOrigin(), IsCustomKey(), CheckVersion(), customNode(), flowMap(), Task (+12 more)

### Community 30 - ".api"
Cohesion: 0.16
Nodes (5): RemoveFile(), ValidKey(), pluginCSP(), portOf(), pluginList

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (38): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+30 more)

### Community 32 - "Project"
Cohesion: 0.07
Nodes (30): Checked, Project, Source, cleanSources(), ParsePage(), Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames() (+22 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Find"
Cohesion: 0.29
Nodes (5): PageQuery, Find(), Query, workdir, workdirs

### Community 35 - "Index"
Cohesion: 0.05
Nodes (28): fileInfo, Index, ParseProblem, pendingEdit, seenMark, assetName(), containsStr(), deleteTask() (+20 more)

### Community 36 - "NewLockCache"
Cohesion: 0.16
Nodes (14): lfsEnv(), Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLFSEnvKeepsCredentialHelper(), TestLockCache() (+6 more)

### Community 37 - "add"
Cohesion: 0.22
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 39 - "Record"
Cohesion: 0.08
Nodes (22): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, appendRecords() (+14 more)

### Community 40 - "time.Time"
Cohesion: 0.09
Nodes (23): lockEntry, Edit, HandEdit, statusRank(), toExport(), writeMarkdown(), Renumbered, LastWrite() (+15 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (11): default_key(), existing_repos(), load_tz(), log_line(), main(), _numeric(), parse_time(), rfc3339() (+3 more)

### Community 42 - "Suite"
Cohesion: 0.13
Nodes (9): milestoneJSON, projectJSON, Adapters, Field, Intake, Labels, Pipeline, Template (+1 more)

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
Cohesion: 0.11
Nodes (14): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain, Commands, Credits (+6 more)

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
Cohesion: 0.15
Nodes (10): Metrics, row, median(), ratio(), cell(), count(), usd(), usdp() (+2 more)

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - "DiffHandEdit"
Cohesion: 0.25
Nodes (7): LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), parseLog()

### Community 58 - "badRequest"
Cohesion: 0.18
Nodes (6): ContentHash(), badRequest(), decode(), isLoopback(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.09
Nodes (17): releasesFile, TestRemoveWithRetry(), TestWriteFileAtomic(), gated(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry() (+9 more)

### Community 61 - "suiteNow"
Cohesion: 0.13
Nodes (35): applyNewTemplate(), applyShow(), applyWords(), closeDrawer(), createTask(), currentView(), customValues(), deleteView() (+27 more)

### Community 62 - "net/http.Request"
Cohesion: 0.13
Nodes (4): cleanList(), nonNil(), nonNilMap(), Server

### Community 63 - ".RepoLink"
Cohesion: 0.28
Nodes (5): ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 64 - "hub"
Cohesion: 0.25
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 65 - "t"
Cohesion: 0.13
Nodes (32): archiveNote(), closeProjectMenu(), deleteSuiteFile(), docsNote(), fillParts(), fmtDuration(), loadSuiteFile(), med() (+24 more)

### Community 66 - "entry"
Cohesion: 0.21
Nodes (8): TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine, transcriptUsage, spentJSON

### Community 67 - "vcs.Detector"
Cohesion: 0.12
Nodes (17): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), testDetector(), TestEmptyResultsExpireSoon() (+9 more)

### Community 68 - "git"
Cohesion: 0.13
Nodes (13): gitLFS, Branch(), git(), Revision(), startDetached(), startDetached(), hideWindow(), hideWindow() (+5 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "Compute"
Cohesion: 0.18
Nodes (21): Group, Options, Price, Prices, Query, QueueDay, Report, taskStats (+13 more)

### Community 71 - "fixture"
Cohesion: 0.43
Nodes (7): deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestSinceAndTask()

### Community 82 - ".handler"
Cohesion: 0.13
Nodes (3): isUserError(), isUIAsset(), apiFunc

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Running"
Cohesion: 0.15
Nodes (17): lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), Info, infoPath(), ReadInfo() (+9 more)

### Community 89 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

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
Cohesion: 0.40
Nodes (5): localIndex(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 97 - "lore"
Cohesion: 0.22
Nodes (9): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+1 more)

### Community 101 - "lockable"
Cohesion: 0.14
Nodes (15): lockCall, cleanLockPath(), cmdError(), hasGitLFS(), hasLockable(), lockable(), parseLFSLocks(), parseLoreLocks() (+7 more)

### Community 103 - "api"
Cohesion: 0.14
Nodes (39): api(), connectEvents(), createPage(), deleteProject(), docURL(), drawerAction(), editPage(), el() (+31 more)

### Community 105 - "ref"
Cohesion: 0.67
Nodes (3): ref(), rewrite(), sub()

### Community 107 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 109 - ".FindString"
Cohesion: 0.24
Nodes (4): FindOptions, parseTS(), splitList(), index_FindAll()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 287 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **42 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `net/http.Request` to `Service`, `server.go`, `.catalog`, `Open`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `Syncer`, `.api`, `startWithProject`, `Project`, `Index`, `add`, `time.Duration`, `badRequest`, `hub`, `.kbRoutes`, `.handler`, `Running`, `localIndex`, `.FindString`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `Find`, `add`, `server.go`, `time.Time`, `.DocsShow`, `connect`, `.New`, `Open`, `Caller`, `github.com/RoyalNoob/quest-map/internal/board.Actor`, `github.com/RoyalNoob/quest-map/internal/board.Project`, `Board`, `net/http.Request`, `.RepoLink`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `Open`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.06542443064182195 - nodes in this community are weakly interconnected._