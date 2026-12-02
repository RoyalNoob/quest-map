# Graph Report - quest-map  (2026-12-02)

## Corpus Check
- 171 files · ~201,013 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: .toml 7, .css 4, (none) 3)

## Summary
- 2213 nodes · 9145 edges · 130 communities (85 shown, 45 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1390 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d3e9001c`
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
- .DocsShow
- index.Watcher
- .saveConfig
- .RefreshAfterWrite
- .MCPServer
- testing.T
- bridge
- Server
- Caller
- Project
- ParseError
- toast
- claude.go
- context.Context
- newFixture
- app.js
- mcpAgent
- wire
- .commitLocked
- Task
- net/http.Request
- startWithProject
- Project
- fixture
- Start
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
- .Rebuild
- .kbRoutes
- Kanzo
- localIndex
- autostart_windows.go
- git
- badRequest
- WriteFileAtomic
- openTask
- .routes
- filter_test.go
- Running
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
- .check
- web/i18n_test.go
- hub
- AcquireLock
- .handler
- headerTransport
- api.js
- .termSQL
- cmdStats
- cmdUpdate
- github.com/RoyalNoob/quest-map/internal/board.Project
- lore
- NewLockCache
- lockable
- t
- slowProvider
- ParseFields
- os/exec.Cmd
- loadSuiteFile
- apiError
- github.com/RoyalNoob/quest-map
- ParseQuery
- fileInfo
- .Locks
- 8. HTTP API and web UI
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

## Communities (130 total, 45 thin omitted)

### Community 0 - "quest-map – Spec & Plan"
Cohesion: 0.09
Nodes (22): How work flows, 10. Tech stack, 11. Plan, 12. Decisions, 13. Open questions, 1. Goals and non-goals, 2. Concepts, 3.1 Layout (+14 more)

### Community 1 - "builds"
Cohesion: 0.08
Nodes (25): archives, format_overrides, formats, name_template, builds, binary, env, flags (+17 more)

### Community 2 - "io.Writer"
Cohesion: 0.24
Nodes (16): cmdInstall(), cmdMCP(), sameDir(), cmdAutostart(), boardRoot(), cmdFind(), cmdReindex(), cmdServe() (+8 more)

### Community 3 - "main.mjs"
Cohesion: 0.10
Nodes (47): addDays(), bugsPerRelease(), burnUp(), csv(), cumulativeFlow(), cycleTimes(), dayEnd(), dayKey() (+39 more)

### Community 4 - "steps"
Cohesion: 0.08
Nodes (26): jobs, release-check, test, os, name, on, pull_request, push (+18 more)

### Community 5 - "Service"
Cohesion: 0.13
Nodes (12): safeShort(), checkTranscriptPath(), clientName(), firstNonEmpty(), pathKey(), subagentFiles(), clientCursor, cursorStore (+4 more)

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
Cohesion: 0.08
Nodes (21): AgentRules, BoardConfig, LogEntry, writeMarkdown(), addedLogLines(), DiffHandEdit(), sameClaim(), samePipeline() (+13 more)

### Community 10 - ".DocsShow"
Cohesion: 0.12
Nodes (15): docOut(), hasTags(), errorf(), DocOut, DocsFindIn, DocsFindOut, DocsGraphIn, DocShowOut (+7 more)

### Community 12 - ".saveConfig"
Cohesion: 0.10
Nodes (7): KBConfig, Milestone, ProjectConfig, CleanRepoPath(), TestCleanRepoPath(), milestoneJSON, projectJSON

### Community 14 - ".MCPServer"
Cohesion: 0.15
Nodes (16): Claim, agentCheck(), checkAgentMayChange(), join(), notAllowed(), sameClaim(), add(), withMessage() (+8 more)

### Community 15 - "testing.T"
Cohesion: 0.07
Nodes (60): TestExport(), TestStopWithNoServer(), TestRemoveWithRetry(), TestUsageSuffix(), TestAgentsMaySetDoneSetting(), TestClaimUnblockedIfRechecksBlockers(), TestUpdateIfChecksUnderTheLock(), TestCheckBlockers() (+52 more)

### Community 16 - "bridge"
Cohesion: 0.23
Nodes (4): Run(), NewSessionID(), bridge, Options

### Community 17 - "Server"
Cohesion: 0.11
Nodes (6): RemoveFile(), ValidKey(), builtinCatalog(), i18nProblem, pluginList, Server

### Community 18 - "Caller"
Cohesion: 0.10
Nodes (20): FormatDuration(), ParseDuration(), TestFormatAndParseDuration(), splitList(), dur(), line(), rowOut(), spentText() (+12 more)

### Community 19 - "Project"
Cohesion: 0.11
Nodes (9): Board, Project, readRecords(), removeNow(), removeWithRetry(), renameWithRetry(), withRetry(), dirExists() (+1 more)

### Community 21 - "toast"
Cohesion: 0.15
Nodes (28): closeProjectMenu(), connectEvents(), createProject(), deleteProject(), fillProjectLists(), loadPlugins(), loadProjects(), loadReleases() (+20 more)

### Community 22 - "claude.go"
Cohesion: 0.26
Nodes (9): ClaudeCode, decodeJSON(), editJSON(), HookCommand(), isOurHook(), readFile(), TestInstallClaudeCodeWithoutCLI(), TestInstallUsesClaudeCLI() (+1 more)

### Community 23 - "context.Context"
Cohesion: 0.22
Nodes (6): Settings, Status, LastWrite(), binary(), netState(), sameDir()

### Community 24 - "newFixture"
Cohesion: 0.07
Nodes (51): gitOut(), setDocs(), TestDocsFolderMustStayInRepo(), TestDocsWithoutWorkingCopy(), TestProjectDocsDoneWhen(), writeFile(), TestDocsGraphDoneWhen(), setGuides() (+43 more)

### Community 25 - "app.js"
Cohesion: 0.05
Nodes (53): ALL_TASKS, applyI18n(), applyWords(), boardKey(), cap(), chosenLang(), closeQuickPick(), DEFAULT_FIELDS (+45 more)

### Community 27 - "wire"
Cohesion: 0.13
Nodes (37): applyTheme(), applyView(), archiveNote(), boardFilter(), boardQuery(), closeDrawer(), docsNote(), drawerAction() (+29 more)

### Community 28 - ".commitLocked"
Cohesion: 0.20
Nodes (10): FormatTokens(), noteRecordText(), signed(), TestFormatTokens(), TestNoteRecordTextKeepsCannotContinue(), trimZero(), firstRun(), laterRun() (+2 more)

### Community 29 - "Task"
Cohesion: 0.10
Nodes (17): field, Retargeted, normID(), birthOrigin(), CheckVersion(), customNode(), flowMap(), Task (+9 more)

### Community 30 - "net/http.Request"
Cohesion: 0.16
Nodes (5): isUserError(), isLoopback(), pluginCSP(), portOf(), apiFunc

### Community 31 - "startWithProject"
Cohesion: 0.09
Nodes (40): newBrowser(), ptr(), sse(), startWithProject(), TestAttachments(), TestBlockedAndBlocks(), TestCloseEndsEventStreams(), TestCrossOriginPostIsRejected() (+32 more)

### Community 32 - "Project"
Cohesion: 0.08
Nodes (26): Checked, Source, cleanSources(), ParsePage(), ValidSlug(), globMatch(), MatchFrom(), Check() (+18 more)

### Community 33 - "fixture"
Cohesion: 0.14
Nodes (35): appendForeign(), editFile(), ownRecords(), recordIDs(), TestEditsWhileWaitingAreRecordedOnce(), TestFailedIndexWriteRecordsNothing(), TestFixingABrokenFileRecordsTheEdit(), TestHandEditIsRecordedAfterTheWait() (+27 more)

### Community 34 - "Start"
Cohesion: 0.07
Nodes (33): Options, Open(), newBareFixture(), TestLoreServerEndToEnd(), TestLoreWorkspacePicksProject(), TestShowLockedAssetLFS(), fixtureWith(), New() (+25 more)

### Community 35 - "Index"
Cohesion: 0.14
Nodes (6): Index, ParseProblem, pendingEdit, seenMark, containsStr(), truncRunes()

### Community 36 - "Lock"
Cohesion: 0.28
Nodes (8): LockCache, lockCall, lockEntry, cleanLockPath(), parseLFSLocks(), parseLoreLocks(), TestParseLFSLocks(), TestParseLoreLocks()

### Community 37 - "entry"
Cohesion: 0.31
Nodes (7): TestPartialTranscriptLineWaits(), scanTranscript(), entry, fileCursor, transcriptFile, transcriptUsage, spentJSON

### Community 39 - "board.Record"
Cohesion: 0.13
Nodes (11): appendRecords(), appendRecordsNow(), countsUsage(), measuredSessions(), SumUsage(), sumUsage(), gated(), resolveOwner() (+3 more)

### Community 40 - "Status"
Cohesion: 0.08
Nodes (22): Edit, HandEdit, toExport(), newID(), TestAppendAfterPartialLine(), TestNewIDSortsByTimeAndIsMonotonic(), editList(), Doer (+14 more)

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
Cohesion: 0.13
Nodes (31): allFields(), blockedChip(), bulkBar(), cardFor(), column(), currentView(), customFields(), deleteView() (+23 more)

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

### Community 52 - ".Rebuild"
Cohesion: 0.22
Nodes (10): assetName(), deleteTask(), effectivePriority(), insertActivity(), insertReleases(), insertRepos(), nullStr(), ts() (+2 more)

### Community 55 - "localIndex"
Cohesion: 0.40
Nodes (5): localIndex(), LoadSettings(), TestLoadSettings(), IntakeSettings, Settings

### Community 56 - "autostart_windows.go"
Cohesion: 0.29
Nodes (3): autostartCommand(), autostartOn(), TestAutostartCommandQuoting()

### Community 57 - "git"
Cohesion: 0.21
Nodes (11): Slugify(), TestPagesFromTwoCopiesMerge(), TestSlugAvoidsWindowsDeviceNames(), TestSlugify(), Branch(), git(), Revision(), TestVisionItemsFromTwoCopiesMerge() (+3 more)

### Community 58 - "badRequest"
Cohesion: 0.16
Nodes (6): ContentHash(), badRequest(), decode(), errString(), suiteFileVersion(), writeSuiteFile()

### Community 60 - "WriteFileAtomic"
Cohesion: 0.17
Nodes (9): releasesFile, TestWriteFileAtomic(), WriteFileAtomic(), writeFileAtomic(), writeFileAtomicNow(), ensureLines(), loadOrigin(), Release (+1 more)

### Community 61 - "openTask"
Cohesion: 0.17
Nodes (21): bulkPatch(), cardKey(), cellKeys(), customCell(), customInputs(), fieldHelp(), fieldName(), filterTerms() (+13 more)

### Community 62 - ".routes"
Cohesion: 0.24
Nodes (3): cleanList(), nonNil(), nonNilMap()

### Community 63 - "filter_test.go"
Cohesion: 0.48
Nodes (6): Parse(), TestParse(), TestParseEdgeCases(), TestParseEmpty(), TestParseErrors(), TestStringRoundTrips()

### Community 64 - "Running"
Cohesion: 0.22
Nodes (10): cmdUsageHook(), TestShutdownNeedsTheToken(), TestEnsureServerNeverStartsATestBinary(), EnsureServer(), Info, Call(), CallJSON(), CallJSONTimeout() (+2 more)

### Community 65 - "fillDrawer"
Cohesion: 0.17
Nodes (24): applyNewTemplate(), applyShow(), createTask(), customValues(), discKey(), discShow(), fillDrawer(), fillTemplates() (+16 more)

### Community 66 - "plugins/plugins.go"
Cohesion: 0.50
Nodes (3): Load(), read(), View

### Community 67 - "vcs.Detector"
Cohesion: 0.12
Nodes (17): defaultPort(), dirKey(), isWindowsPath(), splitPort(), sshHostname(), TestAliasRejectsUnsafeHosts(), testDetector(), TestEmptyResultsExpireSoon() (+9 more)

### Community 69 - "quest-map user guide"
Cohesion: 0.17
Nodes (12): Board, Builds, Docs, Guides, Insights, Knowledge, Milestones, Plugins and Reports (+4 more)

### Community 70 - "quest-map"
Cohesion: 0.25
Nodes (6): Git workflow (standing instruction from the user), graphify, Graphify (keep the code graph current), Project management: quest-map, quest-map, Toolchain

### Community 71 - "Compute"
Cohesion: 0.08
Nodes (33): Group, Metrics, Options, Prices, Query, QueueDay, Report, row (+25 more)

### Community 73 - "Resolver"
Cohesion: 0.33
Nodes (3): AssetResolver, Resolver(), TestUnrealResolver()

### Community 82 - "workdirs"
Cohesion: 0.18
Nodes (6): PageQuery, searchTerms(), Find(), Query, workdir, workdirs

### Community 84 - ".check"
Cohesion: 0.21
Nodes (6): hasTask(), missing(), TestUnder(), under(), checker, diffOut

### Community 87 - "web/i18n_test.go"
Cohesion: 0.44
Nodes (8): catalog(), file(), has(), placeholders(), TestKeysUsedAreInEnglish(), TestNoHardCodedTextInPage(), TestNoHardCodedTextInScript(), TestTranslationsAreComplete()

### Community 88 - "hub"
Cohesion: 0.23
Nodes (5): eventFromChange(), newHub(), removeInfo(), Event, hub

### Community 89 - "AcquireLock"
Cohesion: 0.23
Nodes (10): lockFree(), stopServer(), TestStopAsksTheServerToShutDown(), waitLockFree(), AcquireLock(), infoPath(), ReadInfo(), runDir() (+2 more)

### Community 91 - "headerTransport"
Cohesion: 0.29
Nodes (3): Headers(), headerTransport, hdrTransport

### Community 92 - "api.js"
Cohesion: 0.20
Nodes (4): blobURLs, catalog, listeners, pending

### Community 93 - ".termSQL"
Cohesion: 0.18
Nodes (6): Term, Keys(), ftsQuery(), globToLike(), likeEscape(), yesNo()

### Community 94 - "cmdStats"
Cohesion: 0.20
Nodes (9): cmdExport(), idNum(), parseFlags(), statusRank(), cmdStats(), pickProject(), count(), usd() (+1 more)

### Community 95 - "cmdUpdate"
Cohesion: 0.16
Nodes (16): releaseServer(), TestDownloadAndReplace(), TestDownloadRefusesABadChecksum(), TestNewer(), TestUpdateCheck(), assetName(), cmdUpdate(), currentVersion() (+8 more)

### Community 96 - "github.com/RoyalNoob/quest-map/internal/board.Project"
Cohesion: 0.15
Nodes (8): lockLines(), orUnknown(), TestLockLines(), capitalize(), FeedbackIn, LockOut, LockState, NewIn

### Community 97 - "lore"
Cohesion: 0.20
Nodes (10): lore, 4.1 Suites, 4.2 Adapters, 4.3 The game-dev suite (`gamedev-unreal`), 4.4 Localization, 4.5 Knowledge base (after v1, M9), 4.6 Project docs (after v1, M12), 4.7 Guides (after v1, M13) (+2 more)

### Community 100 - "NewLockCache"
Cohesion: 0.28
Nodes (9): Match(), NewLockCache(), lfsRepo(), TestGitLFSLocks(), TestGitLFSNoLoginNoHang(), TestLockCache(), TestLockCacheDetachedAndShared(), TestLoreOffline() (+1 more)

### Community 101 - "lockable"
Cohesion: 0.13
Nodes (15): gitLFS, cmdError(), hasGitLFS(), hasLockable(), lfsEnv(), lockable(), TestHasLockable(), TestLFSEnvKeepsCredentialHelper() (+7 more)

### Community 103 - "t"
Cohesion: 0.13
Nodes (48): api(), createPage(), docURL(), drawGraph(), editPage(), el(), fileFeedback(), fmtDate() (+40 more)

### Community 105 - "ParseFields"
Cohesion: 0.20
Nodes (8): token, isKeyword(), ParseFields(), searchable(), tokenize(), unquote(), openFilter(), View

### Community 107 - "os/exec.Cmd"
Cohesion: 0.29
Nodes (6): startDetached(), startDetached(), hideWindow(), RunTree(), hideWindow(), RunTree()

### Community 109 - "loadSuiteFile"
Cohesion: 0.44
Nodes (9): deleteSuiteFile(), loadSuiteFile(), openSuiteEditor(), refreshSuite(), saveSuiteFile(), suiteDirty(), suiteError(), suiteFileState() (+1 more)

### Community 124 - "ParseQuery"
Cohesion: 0.33
Nodes (5): ParseQuery(), splitWords(), TestParseQuery(), TestValidRev(), TestStaleFilterBeforeLimit()

### Community 125 - "fileInfo"
Cohesion: 0.43
Nodes (6): fileInfo, isCanonical(), pickKeeper(), readFileRetry(), readTaskFile(), taskFiles()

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 291 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **45 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Server` connect `Server` to `Service`, `server.go`, `index.Watcher`, `.MCPServer`, `Caller`, `context.Context`, `net/http.Request`, `startWithProject`, `Project`, `Start`, `Index`, `Lock`, `.kbRoutes`, `localIndex`, `badRequest`, `.routes`, `Running`, `.FindString`, `Compute`, `hub`, `.handler`, `lockable`?**
  _High betweenness centrality (0.080) - this node is a cross-community bridge._
- **What connects `github.com/RoyalNoob/quest-map` to the rest of the system?**
  _1 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `quest-map – Spec & Plan` be split into smaller, more focused modules?**
  _Cohesion score 0.09420289855072464 - nodes in this community are weakly interconnected._
- **Why does `Index` connect `Index` to `io.Writer`, `Service`, `server.go`, `.DocsShow`, `index.Watcher`, `.RefreshAfterWrite`, `Server`, `Caller`, `newFixture`, `Task`, `fixture`, `Start`, `board.Record`, `Status`, `docs/docs.go`, `.Rebuild`, `localIndex`, `badRequest`, `.FindString`, `Compute`, `workdirs`, `.check`, `.termSQL`, `fileInfo`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **Should `builds` be split into smaller, more focused modules?**
  _Cohesion score 0.07692307692307693 - nodes in this community are weakly interconnected._
- **Why does `agent` connect `quest-map – Spec & Plan` to `server.go`, `mcpAgent`, `testing.T`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `main.mjs` be split into smaller, more focused modules?**
  _Cohesion score 0.0988235294117647 - nodes in this community are weakly interconnected._