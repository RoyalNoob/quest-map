# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~200,824 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2210 nodes · 9135 edges · 130 communities (86 shown, 44 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1390 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c9e42ece`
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
- wire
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
- fixture
- Index
- Lock
- entry
- ruleError
- board.Record
- Status
- kanzo_export.py
- Suite
- connect
- label
- Live
- suite_test.go
- autostart_other.go
- adapter.go
- quest-map
- docs/docs.go
- removeWithRetry
- .kbRoutes
- Kanzo
- time.Duration
- autostart_windows.go
- .check
- badRequest
- WriteFileAtomic
- openTask
- .routes
- filter_test.go
- FormatDuration
- fillDrawer
- plugins/plugins.go
- vcs.Detector
- .FindString
- quest-map user guide
- quest-map
- Compute
- install.sh script
- Resolver
- workdirs
- newer
- web/i18n_test.go
- Start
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
- t
- slowProvider
- ParseFields
- os/exec.Cmd
- .RepoLink
- apiError
- github.com/RoyalNoob/quest-map
- ParseQuery
- .Locks
- 8. HTTP API and web UI
- boardsync/sync_test.go
- .SetSettings

## God Nodes (most connected - your core abstractions)
1. `Server` - 135 edges
2. `Service` - 98 edges
3. `t()` - 92 edges
4. `Project` - 75 edges
5. `Task` - 70 edges
6. `Index` - 67 edges
7. `el()` - 61 edges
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

## Communities (130 total, 44 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "run"
Cohesion: 0.14
Nodes (24): cmdInstall(), cmdMCP(), sameDir(), cmdAutostart(), boardRoot(), cmdServe(), cmdExport(), idNum() (+16 more)

### Community 3 - "main.mjs"
Cohesion: 0.07
Nodes (61): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+53 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.12
Nodes (12): capitalize(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore (+4 more)

### Community 6 - "with"
Cohesion: 0.09
Nodes (22): GITHUB_TOKEN, permissions, runs-on, steps, jobs, goreleaser, name, on (+14 more)

### Community 7 - "vision/main.mjs"
Cohesion: 0.21
Nodes (31): activate(), add(), addImage(), ask(), cur(), deleteCanvas(), edit(), fail() (+23 more)

### Community 8 - "server.go"
Cohesion: 0.14
Nodes (6): FormatTokens(), TestFormatTokens(), trimZero(), NoArgs, langJSON, milestoneSummary

### Community 9 - "Board"
Cohesion: 0.11
Nodes (13): LogEntry, addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline(), TestDiffHandEditFindsInsertedNotesAndMovedFrom(), IsCustomKey(), CheckVersion() (+5 more)

### Community 10 - ".DocsShow"
Cohesion: 0.18
Nodes (9): docOut(), hasTags(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut, DocsPlace (+1 more)

### Community 11 - "wire"
Cohesion: 0.26
Nodes (15): archiveNote(), closeDrawer(), column(), docsNote(), idInSearch(), openMilestoneEditor(), openSettings(), projectNow() (+7 more)

### Community 12 - ".saveConfig"
Cohesion: 0.08
Nodes (15): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames() (+7 more)

### Community 13 - "Open"
Cohesion: 0.16
Nodes (14): TestExport(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), Open(), TestOpenKeepsUsersGitFiles(), TestBoardConfigDefaultsAndTimezone(), TestAutoArchive() (+6 more)

### Community 14 - "Service"
Cohesion: 0.12
Nodes (23): splitList(), agentCheck(), checkAgentMayChange(), errorf(), join(), line(), notAllowed(), spentText() (+15 more)

### Community 15 - "testing.T"
Cohesion: 0.06
Nodes (65): TestStopWithNoServer(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+57 more)

### Community 16 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 17 - "Server"
Cohesion: 0.10
Nodes (7): builtinCatalog(), errString(), writeJSON(), FeedbackIn, i18nProblem, pluginList, Server

### Community 18 - "TaskOut"
Cohesion: 0.14
Nodes (11): lockLines(), orUnknown(), TestLockLines(), brief, ClaimOut, LockOut, LockState, SpentOut (+3 more)

### Community 19 - "Board"
Cohesion: 0.11
Nodes (8): AgentRules, Board, BoardConfig, renameWithRetry(), dirExists(), loadBoardConfig(), boardZone(), TestBoardZone()

### Community 21 - "t"
Cohesion: 0.18
Nodes (31): api(), bulkPatch(), createProject(), deleteProject(), deleteSuiteFile(), drawerAction(), fileFeedback(), loadBoard() (+23 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "context.Context"
Cohesion: 0.30
Nodes (5): Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.08
Nodes (43): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+35 more)

### Community 25 - "app.js"
Cohesion: 0.06
Nodes (50): ALL_TASKS, applyI18n(), applyTheme(), applyWords(), boardKey(), cap(), chosenLang(), closeQuickPick() (+42 more)

### Community 27 - "toast"
Cohesion: 0.14
Nodes (28): boardFilter(), boardQuery(), knownAssignees(), loadMeta(), loadPlugins(), main(), mountPlugin(), myName() (+20 more)

### Community 28 - ".commitLocked"
Cohesion: 0.17
Nodes (10): noteRecordText(), readRecords(), signed(), TestNoteRecordTextKeepsCannotContinue(), firstRun(), laterRun(), ptrTo(), TestDemoBoard() (+2 more)

### Community 29 - "yaml.Node"
Cohesion: 0.22
Nodes (12): field, customNode(), flowMap(), isEmptyNode(), listField(), listNode(), nullNode(), sameValue() (+4 more)

### Community 30 - "net/http.Request"
Cohesion: 0.11
Nodes (8): RemoveFile(), ValidKey(), isLoopback(), newHub(), pluginCSP(), portOf(), Event, hub

### Community 31 - "startWithProject"
Cohesion: 0.08
Nodes (41): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+33 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (25): Checked, Project, Source, cleanSources(), ParsePage(), globMatch(), MatchFrom(), Check() (+17 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "fixture"
Cohesion: 0.13
Nodes (19): Options, Open(), newBareFixture(), TestLoreServerEndToEnd(), TestLoreWorkspacePicksProject(), TestShowLockedAssetLFS(), fixtureWith(), note() (+11 more)

### Community 35 - "Index"
Cohesion: 0.05
Nodes (28): fileInfo, Index, ParseProblem, pendingEdit, seenMark, assetName(), containsStr(), deleteTask() (+20 more)

### Community 36 - "Lock"
Cohesion: 0.17
Nodes (13): LockCache, lockCall, lockEntry, cleanLockPath(), cmdError(), lfsEnv(), Match(), parseLFSLocks() (+5 more)

### Community 37 - "entry"
Cohesion: 0.21
Nodes (8): TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptLine, transcriptUsage, spentJSON

### Community 39 - "board.Record"
Cohesion: 0.11
Nodes (14): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), newID(), SumUsage(), sumUsage(), TestAppendAfterPartialLine() (+6 more)

### Community 40 - "Status"
Cohesion: 0.09
Nodes (21): Edit, HandEdit, statusRank(), toExport(), editList(), Doer, Pipeline, Priority (+13 more)

### Community 41 - "kanzo_export.py"
Cohesion: 0.14
Nodes (14): default_key(), existing_repos(), load_tz(), log_line(), main(), ref(), rewrite(), sub() (+6 more)

### Community 42 - "Suite"
Cohesion: 0.16
Nodes (7): Adapters, Field, Intake, Labels, Pipeline, Template, Words

### Community 43 - "connect"
Cohesion: 0.20
Nodes (15): claimedID(), connect(), TestMCPAgentsAndDone(), TestMCPClaimsOfAnotherSession(), TestMCPConcurrentSiblingCalls(), TestMCPStructuredReplyCarriesMessage(), TestMCPSubagentsSharingASession(), TestMCPTranscriptLinkAttribution() (+7 more)

### Community 44 - "label"
Cohesion: 0.15
Nodes (26): allFields(), applyView(), blockedChip(), bulkBar(), cardFor(), currentView(), customFields(), deleteView() (+18 more)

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

### Community 52 - "removeWithRetry"
Cohesion: 0.20
Nodes (5): TestRemoveWithRetry(), removeNow(), removeWithRetry(), withRetry(), safeFileName()

### Community 55 - "time.Duration"
Cohesion: 0.14
Nodes (11): Metrics, row, median(), ratio(), cell(), newRateLimiter(), LoadSettings(), TestLoadSettings() (+3 more)

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - ".check"
Cohesion: 0.21
Nodes (8): gitLFS, Branch(), git(), Revision(), GitRoot(), TestGitRoot(), checker, diffOut

### Community 58 - "badRequest"
Cohesion: 0.17
Nodes (5): ContentHash(), badRequest(), decode(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.17
Nodes (9): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin(), Release (+1 more)

### Community 61 - "openTask"
Cohesion: 0.15
Nodes (24): cardKey(), cellKeys(), customCell(), customInputs(), fieldHelp(), fieldName(), filterTerms(), listDiff() (+16 more)

### Community 62 - ".routes"
Cohesion: 0.24
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 64 - "FormatDuration"
Cohesion: 0.20
Nodes (7): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), Claim, dur(), rowOut(), sameClaim()

### Community 65 - "fillDrawer"
Cohesion: 0.15
Nodes (27): applyNewTemplate(), applyShow(), createTask(), customValues(), discKey(), discShow(), fillDrawer(), fillProjectLists() (+19 more)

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

### Community 71 - "Compute"
Cohesion: 0.14
Nodes (28): Group, Options, Price, Prices, Query, QueueDay, Report, taskStats (+20 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 82 - "workdirs"
Cohesion: 0.26
Nodes (5): PageQuery, Find(), Query, workdir, workdirs

### Community 84 - "newer"
Cohesion: 0.67
Nodes (3): TestNewer(), newer(), semver()

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "Start"
Cohesion: 0.10
Nodes (20): TestShutdownNeedsTheToken(), startAgent(), TestProxySurvivesServerRestart(), TestTwoAgentsInOneRepo(), personActor(), eventFromChange(), infoPath(), newToken() (+12 more)

### Community 89 - "Running"
Cohesion: 0.13
Nodes (21): cmdUsageHook(), cmdFind(), cmdReindex(), localIndex(), printRenumbered(), cmdStop(), lockFree(), stopServer() (+13 more)

### Community 90 - ".handler"
Cohesion: 0.18
Nodes (3): isUserError(), isUIAsset(), apiFunc

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.18
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 94 - "loadWarnings"
Cohesion: 0.29
Nodes (10): connectEvents(), loadSync(), loadWarnings(), pluginEvent(), refreshCounts(), renderSync(), scheduleReload(), syncNow() (+2 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.23
Nodes (11): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestUpdateCheck(), assetName(), download(), extract(), get() (+3 more)

### Community 96 - "add"
Cohesion: 0.20
Nodes (4): searchTerms(), add(), safeShort(), withMessage()

### Community 97 - "lore"
Cohesion: 0.15
Nodes (12): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+4 more)

### Community 101 - "lockable"
Cohesion: 0.18
Nodes (11): hasGitLFS(), hasLockable(), lockable(), TestHasLockable(), TestLockableNested(), GitEnv(), gitEnv(), GitRemoteEnv() (+3 more)

### Community 103 - "t"
Cohesion: 0.14
Nodes (37): closeProjectMenu(), createPage(), docURL(), editPage(), el(), fillParts(), fmtDateTime(), fmtNum() (+29 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.25
Nodes (7): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree(), HideWindow()

### Community 109 - ".RepoLink"
Cohesion: 0.28
Nodes (5): ProjectCreateIn, ProjectOut, ProjectsOut, RepoLinkIn, RepoOut

### Community 124 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 127 - ".Locks"
Cohesion: 0.27
Nodes (6): Lock, LockProvider, CheckVCS(), keys(), LockProviderNamed(), TestPathResolverAndRegistry()

### Community 128 - "8. HTTP API and web UI"
Cohesion: 0.29
Nodes (7): link, 8.1 Local server, 8.2 Feedback intake listener (opt-in), 8.3 UI, 8.4 Insights, 8.5 UI plugins (after v1, M10–M11), 8. HTTP API and web UI

### Community 130 - "boardsync/sync_test.go"
Cohesion: 0.62
Nodes (6): New(), clone(), gitT(), repo(), TestBinaryConflictStaysUnresolved(), TestBoardInSubfolderIsOff()

## Knowledge Gaps
- **1 isolated node(s):** `github.com/RoyalNoob/quest-map`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 290 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **44 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `add`, `Project`, `Index`, `Lock`, `Service`, `badRequest`, `.FindString`, `server.go`, `Open`, `.routes`, `time.Duration`, `.kbRoutes`, `context.Context`, `Start`, `Running`, `.handler`, `net/http.Request`, `startWithProject`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Index` connect `Index` to `Project`, `add`, `fixture`, `fixture`, `.FindString`, `Service`, `board.Record`, `Status`, `Board`, `server.go`, `.RepoLink`, `Service`, `Server`, `docs/docs.go`, `time.Duration`, `Running`, `badRequest`, `.termSQL`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `Service` connect `Service` to `add`, `Project`, `fixture`, `FormatDuration`, `.FindString`, `server.go`, `Status`, `.DocsShow`, `.RepoLink`, `Service`, `Server`, `workdirs`, `Board`, `TaskOut`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `run` be split into smaller, more focused modules?**
  _Cohesion score 0.1402116402116402 - nodes in this community are weakly interconnected._