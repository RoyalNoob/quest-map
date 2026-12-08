# Graph Report - quest-map  (2026-12-09)

## Corpus Check
- 175 files · ~203,766 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2239 nodes · 9332 edges · 127 communities (83 shown, 44 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1397 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8b895f65`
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
- Lock
- Index
- WriteFileAtomic
- Info
- yaml.Node
- testBoard
- board.Board
- Server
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
- .MovedTo
- .DocsShow
- entry
- ruleError
- LoadSettings
- .handler
- kanzo_export.py
- Suite
- fixture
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
- autostart_windows.go
- slowProvider
- badRequest
- Release
- openTask
- .routes
- time.Duration
- New
- fillDrawer
- add
- vcs.Detector
- .project
- quest-map user guide
- Running
- board.Record
- install.sh script
- DiffHandEdit
- .lockState
- .check
- web/i18n_test.go
- hub
- removeWithRetry
- .handler
- headerTransport
- api.js
- .termSQL
- plugins/plugins.go
- cmdUpdate
- .clone
- lore
- net/http.Request
- api
- projectJSON
- ParseFields
- .Claim
- apiError
- github.com/RoyalNoob/quest-map
- 8. HTTP API and web UI
- filter_test.go
- boardsync/sync_test.go
- openProjectMenu

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 103 edges
3. `t()` - 94 edges
4. `Task` - 70 edges
5. `el()` - 62 edges
6. `Caller` - 56 edges
7. `wire()` - 54 edges
8. `api()` - 53 edges
9. `newFixture()` - 52 edges
10. `toast()` - 43 edges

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

## Communities (127 total, 44 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.14
Nodes (23): cmdInstall(), cmdMCP(), sameDir(), cmdAutostart(), boardRoot(), cmdServe(), printRenumbered(), cmdExport() (+15 more)

### Community 3 - "main.mjs"
Cohesion: 0.07
Nodes (61): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+53 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - ".IngestTranscript"
Cohesion: 0.14
Nodes (11): capitalize(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore (+3 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.21
Nodes (31): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+23 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (4): Price, NoArgs, langJSON, milestoneSummary

### Community 9 - ".commitLocked"
Cohesion: 0.13
Nodes (10): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard() (+2 more)

### Community 10 - "Lock"
Cohesion: 0.16
Nodes (11): Lock, LockCache, lockCall, lockEntry, LockProvider, cleanLockPath(), cmdError(), parseLFSLocks() (+3 more)

### Community 11 - "Index"
Cohesion: 0.06
Nodes (26): Change, fileInfo, ParseProblem, pendingEdit, Renumbered, seenMark, Watcher, assetName() (+18 more)

### Community 12 - "WriteFileAtomic"
Cohesion: 0.10
Nodes (9): KBConfig, Milestone, ProjectConfig, TestWriteFileAtomic(), WriteFileAtomic(), CleanRepoPath(), TestCleanRepoPath(), ensureLines() (+1 more)

### Community 13 - "Info"
Cohesion: 0.18
Nodes (14): cmdStop(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), infoPath(), ReadInfo() (+6 more)

### Community 14 - "yaml.Node"
Cohesion: 0.11
Nodes (19): field, birthOrigin(), IsCustomKey(), CheckVersion(), customNode(), flowMap(), Task, isEmptyNode() (+11 more)

### Community 15 - "testBoard"
Cohesion: 0.06
Nodes (62): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+54 more)

### Community 16 - "board.Board"
Cohesion: 0.16
Nodes (5): AgentRules, BoardConfig, dirExists(), loadBoardConfig(), TestTrashProject()

### Community 17 - "Server"
Cohesion: 0.15
Nodes (4): builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - "Caller"
Cohesion: 0.11
Nodes (20): Claim, agentCheck(), checkAgentMayChange(), errorf(), join(), notAllowed(), sameClaim(), AdvanceIn (+12 more)

### Community 19 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 21 - "t"
Cohesion: 0.12
Nodes (43): archiveNote(), closeDrawer(), createPage(), deleteSuiteFile(), docsNote(), editPage(), fmtDateTime(), fmtDuration() (+35 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "boardsync.Syncer"
Cohesion: 0.30
Nodes (5): Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (51): ParseQuery(), splitWords(), TestAttach(), TestProjectRename(), gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy() (+43 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (57): ALL_TASKS, allFields(), applyTheme(), applyView(), boardKey(), cap(), cost(), DEFAULT_FIELDS (+49 more)

### Community 27 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 28 - "context.Context"
Cohesion: 0.13
Nodes (14): gitLFS, hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), TestLockableNested() (+6 more)

### Community 29 - "Status"
Cohesion: 0.10
Nodes (20): Edit, statusRank(), toExport(), editList(), CleanCustom(), CleanName(), CleanNames(), Doer (+12 more)

### Community 30 - "net/http.Request"
Cohesion: 0.13
Nodes (7): RemoveFile(), ValidKey(), isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (39): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+31 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (27): Checked, Source, PageQuery, cleanSources(), globMatch(), MatchFrom(), Check(), Find() (+19 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.09
Nodes (30): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles(), TestBoardConfigDefaultsAndTimezone() (+22 more)

### Community 35 - ".MovedTo"
Cohesion: 0.18
Nodes (3): Retargeted, normID(), safeFileName()

### Community 36 - ".DocsShow"
Cohesion: 0.20
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 37 - "entry"
Cohesion: 0.21
Nodes (8): TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine, transcriptUsage, spentJSON

### Community 39 - "LoadSettings"
Cohesion: 0.50
Nodes (4): LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.19
Nodes (6): Adapters, Field, Intake, Pipeline, Template, Words

### Community 43 - "fixture"
Cohesion: 0.12
Nodes (24): Options, Open(), claimedID(), connect(), fixtureWith(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls() (+16 more)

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
Cohesion: 0.13
Nodes (15): pathResolver, unrealResolver, CheckVCS(), cleanSegments(), entryName(), fileExists(), findPlugin(), AssetResolver (+7 more)

### Community 49 - "quest-map"
Cohesion: 0.20
Nodes (8): Commands, Credits, Develop, Install, License, quest-map, Release, Start

### Community 50 - "docs/docs.go"
Cohesion: 0.10
Nodes (13): Doc, cutFrontMatter(), isFolderPage(), links(), NewSet(), Parse(), stripCode(), TestParse() (+5 more)

### Community 52 - ".WritePage"
Cohesion: 0.27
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

### Community 60 - "Release"
Cohesion: 0.36
Nodes (3): releasesFile, Release, ReleaseOut

### Community 61 - "openTask"
Cohesion: 0.12
Nodes (43): blockedChip(), bulkBar(), bulkPatch(), cardFor(), cardKey(), cellKeys(), closeQuickPick(), column() (+35 more)

### Community 62 - ".routes"
Cohesion: 0.16
Nodes (6): boardZone(), cleanList(), defaultsJSON(), nonNil(), nonNilMap(), TestBoardZone()

### Community 63 - "time.Duration"
Cohesion: 0.09
Nodes (27): Group, Metrics, Options, Prices, Query, QueueDay, Report, row (+19 more)

### Community 64 - "New"
Cohesion: 0.15
Nodes (16): Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+8 more)

### Community 65 - "fillDrawer"
Cohesion: 0.11
Nodes (34): applyI18n(), applyNewTemplate(), applyShow(), applyWords(), createTask(), currentView(), customValues(), deleteView() (+26 more)

### Community 66 - "add"
Cohesion: 0.22
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 67 - "vcs.Detector"
Cohesion: 0.16
Nodes (11): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), validSSHHost(), isLoreScheme() (+3 more)

### Community 68 - ".project"
Cohesion: 0.14
Nodes (10): MilestoneListIn, MilestoneOut, MilestoneSetIn, MilestonesOut, ProjectCreateIn, ProjectOut, ProjectRenameIn, ProjectsOut (+2 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "Running"
Cohesion: 0.24
Nodes (10): cmdUsageHook(), cmdFind(), cmdReindex(), localIndex(), Info, Call(), CallJSON(), CallJSONTimeout() (+2 more)

### Community 71 - "board.Record"
Cohesion: 0.11
Nodes (14): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), newID(), SumUsage(), sumUsage(), TestAppendAfterPartialLine() (+6 more)

### Community 73 - "DiffHandEdit"
Cohesion: 0.20
Nodes (8): HandEdit, LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), parseLog()

### Community 82 - ".lockState"
Cohesion: 0.22
Nodes (7): lockLines(), orUnknown(), TestLockLines(), LockOut, LockState, workdir, workdirs

### Community 84 - ".check"
Cohesion: 0.09
Nodes (18): TestPagesFromTwoCopiesMerge(), Branch(), git(), hasTask(), missing(), Revision(), under(), startDetached() (+10 more)

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.25
Nodes (4): eventFromChange(), newHub(), Event, hub

### Community 89 - "removeWithRetry"
Cohesion: 0.24
Nodes (8): TestRemoveWithRetry(), gated(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry(), writeFileAtomic(), writeFileAtomicNow()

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
Cohesion: 0.25
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 94 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 95 - "cmdUpdate"
Cohesion: 0.16
Nodes (16): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestNewer(), TestUpdateCheck(), assetName(), cmdUpdate(), currentVersion() (+8 more)

### Community 97 - "lore"
Cohesion: 0.15
Nodes (12): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+4 more)

### Community 103 - "api"
Cohesion: 0.14
Nodes (42): api(), boardFilter(), connectEvents(), createProject(), deleteProject(), drawerAction(), fileFeedback(), fillProjectLists() (+34 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (3): parseTS(), splitList(), index_FindAll()

### Community 109 - ".Claim"
Cohesion: 0.10
Nodes (21): FormatDuration(), FormatTokens(), ParseDuration(), TestFormatAndParseDuration(), TestFormatTokens(), trimZero(), dur(), claimRank() (+13 more)

### Community 125 - "8. HTTP API and web UI"
Cohesion: 0.25
Nodes (7): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI

### Community 129 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.33
Nodes (7): Settings, New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

### Community 132 - "openProjectMenu"
Cohesion: 0.47
Nodes (6): closeProjectMenu(), fillParts(), openDeleteProject(), openProjectMenu(), openRenameProject(), projectMenuOutside()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 293 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **44 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `.IngestTranscript`, `server.go`, `Lock`, `Index`, `Caller`, `boardsync.Syncer`, `net/http.Request`, `startWithProject`, `Project`, `Start`, `LoadSettings`, `.handler`, `.FindString`, `badRequest`, `.routes`, `time.Duration`, `add`, `Running`, `hub`, `.handler`, `net/http.Request`?**
  _High betweenness centrality (0.062) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `Start`, `mcpAgent`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `.IngestTranscript` to `New`, `Project`, `add`, `.DocsShow`, `.project`, `server.go`, `fixture`, `.Claim`, `board.Board`, `Server`, `Caller`, `.lockState`, `.check`, `.FindString`, `.handler`, `Status`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `io.Writer` be split into smaller, more focused modules?**
  _Cohesion score 0.13675213675213677 - nodes in this community are weakly interconnected._