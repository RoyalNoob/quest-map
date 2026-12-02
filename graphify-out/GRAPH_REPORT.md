# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~201,211 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2214 nodes · 9148 edges · 129 communities (86 shown, 43 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1390 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6523f6f9`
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
- Project
- Running
- Index
- .saveConfig
- time.Duration
- yaml.Node
- testBoard
- add
- Server
- .MCPServer
- time.Time
- ParseError
- api
- claude.go
- context.Context
- newFixture
- app.js
- mcpAgent
- store
- bridge
- time.Location
- net/http.Request
- startWithProject
- Project
- fixture
- Start
- .MovedTo
- Lock
- entry
- ruleError
- board.Record
- Status
- kanzo_export.py
- Suite
- New
- label
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- fixture
- .kbRoutes
- Kanzo
- .FindString
- autostart_windows.go
- .WritePage
- badRequest
- WriteFileAtomic
- openTask
- .routes
- filter_test.go
- removeWithRetry
- fillDrawer
- plugins/plugins.go
- vcs.Detector
- .Locks
- quest-map user guide
- quest-map
- insights/insights.go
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
- loadSuiteFile
- cmdUpdate
- FormatDuration
- lore
- NewLockCache
- lockable
- t
- slowProvider
- ParseFields
- os/exec.Cmd
- ParseQuery
- apiError
- github.com/RoyalNoob/quest-map
- load_tz
- newer
- FormatTokens
- boardsync/sync_test.go

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 93 edges
4. `Project` - 75 edges
5. `Task` - 70 edges
6. `Index` - 67 edges
7. `el()` - 62 edges
8. `wire()` - 54 edges
9. `api()` - 52 edges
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

## Communities (129 total, 43 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.16
Nodes (23): cmdInstall(), cmdMCP(), cmdUsageHook(), sameDir(), cmdAutostart(), boardRoot(), cmdReindex(), cmdServe() (+15 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.12
Nodes (11): checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore, HookRequest (+3 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.11
Nodes (45): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+37 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (3): NoArgs, langJSON, milestoneSummary

### Community 9 - "Project"
Cohesion: 0.13
Nodes (4): Board, Project, dirExists(), TestTrashProject()

### Community 10 - "Running"
Cohesion: 0.12
Nodes (22): cmdFind(), localIndex(), lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), TestEnsureServerNeverStartsATestBinary(), EnsureServer() (+14 more)

### Community 11 - "Index"
Cohesion: 0.05
Nodes (30): fileInfo, Index, ParseProblem, pendingEdit, Renumbered, seenMark, assetName(), containsStr() (+22 more)

### Community 12 - ".saveConfig"
Cohesion: 0.11
Nodes (7): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), milestoneJSON, projectJSON

### Community 13 - "time.Duration"
Cohesion: 0.15
Nodes (10): Metrics, row, median(), ratio(), cell(), count(), usd(), usdp() (+2 more)

### Community 14 - "yaml.Node"
Cohesion: 0.20
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 15 - "testBoard"
Cohesion: 0.07
Nodes (53): TestStopWithNoServer(), TestUsageSuffix(), TestCheckBlockers(), TestMovedTaskNotFoundNamesNewID(), TestMoveRetargetsBlockers(), clockFrom(), copyBoard(), TestMeasuredRuleIsPerActivityFile() (+45 more)

### Community 16 - "add"
Cohesion: 0.20
Nodes (5): searchTerms(), add(), NewSessionID(), safeShort(), withMessage()

### Community 17 - "Server"
Cohesion: 0.15
Nodes (4): builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - ".MCPServer"
Cohesion: 0.14
Nodes (17): Claim, agentCheck(), checkAgentMayChange(), errorf(), join(), notAllowed(), sameClaim(), AdvanceIn (+9 more)

### Community 19 - "time.Time"
Cohesion: 0.14
Nodes (13): newID(), noteRecordText(), readRecords(), signed(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), TestNoteRecordTextKeepsCannotContinue(), firstRun() (+5 more)

### Community 21 - "api"
Cohesion: 0.14
Nodes (39): api(), bulkPatch(), cap(), connectEvents(), createProject(), deleteProject(), drawerAction(), fileFeedback() (+31 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "context.Context"
Cohesion: 0.22
Nodes (7): Settings, Status, LastWrite(), binary(), netState(), New(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.06
Nodes (56): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+48 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (58): ALL_TASKS, applyI18n(), applyTheme(), boardKey(), chosenLang(), closeQuickPick(), cost(), DEFAULT_FIELDS (+50 more)

### Community 27 - "store"
Cohesion: 0.16
Nodes (25): boardFilter(), boardQuery(), cardKey(), knownAssignees(), loadPlugins(), main(), mountPlugin(), myName() (+17 more)

### Community 28 - "bridge"
Cohesion: 0.25
Nodes (3): Run(), bridge, Options

### Community 29 - "time.Location"
Cohesion: 0.10
Nodes (17): AgentRules, BoardConfig, HandEdit, LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline() (+9 more)

### Community 30 - "net/http.Request"
Cohesion: 0.12
Nodes (7): RemoveFile(), ValidKey(), isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (39): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+31 more)

### Community 32 - "Project"
Cohesion: 0.07
Nodes (32): Checked, Source, PageQuery, cleanSources(), globMatch(), MatchFrom(), Check(), Find() (+24 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.07
Nodes (34): TestExport(), TestShutdownNeedsTheToken(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles(), TestBoardConfigDefaultsAndTimezone() (+26 more)

### Community 36 - "Lock"
Cohesion: 0.24
Nodes (9): LockCache, lockCall, lockEntry, cleanLockPath(), cmdError(), parseLFSLocks(), parseLoreLocks(), TestParseLFSLocks() (+1 more)

### Community 37 - "entry"
Cohesion: 0.12
Nodes (16): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI, assistantLine() (+8 more)

### Community 39 - "board.Record"
Cohesion: 0.13
Nodes (11): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), SumUsage(), sumUsage(), resolveOwner(), TestSpentUsesSessionWideMeasuredSet() (+3 more)

### Community 40 - "Status"
Cohesion: 0.08
Nodes (24): Edit, statusRank(), toExport(), editList(), CleanCustom(), CleanName(), CleanNames(), Doer (+16 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.16
Nodes (12): default_key(), log_line(), main(), ref(), rewrite(), sub(), _numeric(), parse_time() (+4 more)

### Community 42 - "Suite"
Cohesion: 0.16
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "New"
Cohesion: 0.14
Nodes (20): Options, Open(), newBareFixture(), TestLoreServerEndToEnd(), TestLoreWorkspacePicksProject(), TestShowLockedAssetLFS(), claimedID(), connect() (+12 more)

### Community 44 - "label"
Cohesion: 0.21
Nodes (17): allFields(), applyView(), column(), customFields(), doneToggle(), fieldsNow(), laneKey(), laneName() (+9 more)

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

### Community 52 - "fixture"
Cohesion: 0.43
Nodes (7): deref(), f(), fixture(), metric(), TestBaselinePerDiscipline(), TestFixtureMatchesHandCalculation(), TestSinceAndTask()

### Community 55 - ".FindString"
Cohesion: 0.17
Nodes (4): FindOptions, parseTS(), splitList(), index_FindAll()

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - ".WritePage"
Cohesion: 0.22
Nodes (6): ParsePage(), Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), ValidSlug()

### Community 58 - "badRequest"
Cohesion: 0.17
Nodes (5): ContentHash(), badRequest(), decode(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.21
Nodes (7): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), ensureLines(), loadOrigin(), Release, ReleaseOut

### Community 61 - "openTask"
Cohesion: 0.15
Nodes (25): blockedChip(), cardFor(), customCell(), customInputs(), fieldHelp(), fieldName(), filterTerms(), hoverSelect() (+17 more)

### Community 62 - ".routes"
Cohesion: 0.19
Nodes (5): CheckVersion(), cleanList(), defaultsJSON(), nonNil(), nonNilMap()

### Community 63 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 64 - "removeWithRetry"
Cohesion: 0.15
Nodes (9): TestRemoveWithRetry(), gated(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry(), writeFileAtomic(), writeFileAtomicNow() (+1 more)

### Community 65 - "fillDrawer"
Cohesion: 0.11
Nodes (40): applyNewTemplate(), applyShow(), applyWords(), bulkBar(), cellKeys(), createTask(), currentView(), customValues() (+32 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.16
Nodes (11): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), validSSHHost(), isLoreScheme() (+3 more)

### Community 68 - ".Locks"
Cohesion: 0.27
Nodes (6): Lock, LockProvider, CheckVCS(), keys(), LockProviderNamed(), TestPathResolverAndRegistry()

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 71 - "insights/insights.go"
Cohesion: 0.19
Nodes (21): Group, Options, Price, Prices, Query, QueueDay, Report, taskStats (+13 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 82 - ".lockState"
Cohesion: 0.18
Nodes (8): lockLines(), orUnknown(), TestLockLines(), workRoot(), LockOut, LockState, workdir, workdirs

### Community 84 - ".check"
Cohesion: 0.21
Nodes (8): gitLFS, Branch(), git(), Revision(), GitRoot(), TestGitRoot(), checker, diffOut

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 89 - ".RepoLink"
Cohesion: 0.28
Nodes (5): ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 90 - ".handler"
Cohesion: 0.13
Nodes (4): errString(), writeJSON(), isUIAsset(), FeedbackIn

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.18
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 94 - "loadSuiteFile"
Cohesion: 0.50
Nodes (8): deleteSuiteFile(), loadSuiteFile(), openSuiteEditor(), saveSuiteFile(), suiteDirty(), suiteError(), suiteFileState(), wireSuiteEditor()

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "FormatDuration"
Cohesion: 0.11
Nodes (18): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), dur(), claimRank(), line(), rowOut(), spentText() (+10 more)

### Community 97 - "lore"
Cohesion: 0.15
Nodes (12): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+4 more)

### Community 100 - "NewLockCache"
Cohesion: 0.28
Nodes (9): Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+1 more)

### Community 101 - "lockable"
Cohesion: 0.16
Nodes (13): hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper(), TestLockableNested(), GitEnv() (+5 more)

### Community 103 - "t"
Cohesion: 0.14
Nodes (40): archiveNote(), closeDrawer(), closeProjectMenu(), createPage(), docsNote(), editPage(), el(), fillParts() (+32 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.25
Nodes (7): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree(), HideWindow()

### Community 109 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 125 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 127 - "FormatTokens"
Cohesion: 0.67
Nodes (3): FormatTokens(), TestFormatTokens(), trimZero()

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.73
Nodes (5): clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 291 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **43 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `Service`, `server.go`, `Project`, `Running`, `Index`, `time.Duration`, `add`, `context.Context`, `net/http.Request`, `startWithProject`, `Project`, `Start`, `Lock`, `.kbRoutes`, `.FindString`, `badRequest`, `.routes`, `hub`, `.handler`?**
  _High betweenness centrality (0.088) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `Start`, `mcpAgent`?**
  _High betweenness centrality (0.053) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `Project`, `FormatDuration`, `server.go`, `Project`, `Status`, `New`, `add`, `Server`, `.MCPServer`, `time.Time`, `.lockState`, `.FindString`, `newFixture`, `.RepoLink`, `.handler`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._