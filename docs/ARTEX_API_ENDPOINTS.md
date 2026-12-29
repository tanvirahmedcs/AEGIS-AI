# ARTEX HTTP API route inventory

**Upstream commit:** `80e73dab1ab3dfe7ca3b6fc9d2d9f9592e768091`  
**Primary registration:** `server/server.go` in `Server.Handler` route-registration block (lines 1249–1618).  
**Permission wrapper:** `server/routes.go`; all routes are registered with `Server.handle`, which requires a non-zero permission.  
**Extraction:** source-level route registration literals, plus dynamic route families in helper files. This inventory does not replace per-handler request/response schema and side-effect review.

AST reconciliation: **342 permission-wrapped API route registrations** through `s.handle` (328 in `server/server.go`, 14 in helper files: 7 in `finding_traffic.go`, 5 in `sharedbrowser_api.go`, 2 in `side_questions.go`). The server also registers one root SPA fallback (`root.HandleFunc("/")`), which is not an API endpoint; `root.Handle("/api/", api)` is the outer API mux mount. The dynamic side-question loop emits GET/POST/DELETE variants; the AST contract artifact records the concrete registration expressions.

## Registration lines and handlers

| Source line | Method and path expression | Handler / route family | Permission |
|---|---|---|---|
| server/server.go:1249 | `GET /api/auth/status` | `s.authStatus` | Public |
| server/server.go:1250 | `POST /api/auth/init` | `s.authInit` | Public |
| server/server.go:1251 | `POST /api/auth/login` | `s.authLogin` | Public |
| server/server.go:1252 | `POST /api/auth/change-password` | `s.authChangePassword` | Public |
| server/server.go:1253 | `POST /api/auth/logout` | `s.authLogout` | Public |
| server/server.go:1254 | `GET /api/me` | `s.me` | Authenticated |
| server/server.go:1256 | `GET /api/health` | `s.health` | Public |
| server/server.go:1257 | `GET /api/ready` | `s.ready` | Public |
| server/server.go:1258 | `GET /api/stats` | `s.stats` | Authenticated |
| server/server.go:1259 | `GET /api/logs` | `s.getLogs` | Authenticated |
| server/server.go:1260 | `GET /api/logs/history` | `s.getLogsHistory` | Authenticated |
| server/server.go:1261 | `GET /api/logs/stream` | `s.streamLogs` | Authenticated |
| server/server.go:1263 | `GET /api/tasks` | `s.listTasks` | Authenticated |
| server/server.go:1264 | `GET /api/tasks/search` | `s.searchTaskGoals` | Authenticated |
| server/server.go:1265 | `POST /api/tasks` | `s.createTask` | Authenticated |
| server/server.go:1268 | `POST /api/tasks-heavy` | `s.createTask` | Authenticated |
| server/server.go:1269 | `GET /api/skill-gaps` | `s.skillGaps` | Authenticated |
| server/server.go:1270 | `GET /api/task-categories` | `s.pgListTaskCategories` | Authenticated |
| server/server.go:1271 | `POST /api/task-categories` | `s.pgCreateTaskCategory` | Authenticated |
| server/server.go:1272 | `PATCH /api/task-categories/{id}` | `s.pgRenameTaskCategory` | Authenticated |
| server/server.go:1273 | `DELETE /api/task-categories/{id}` | `s.pgDeleteTaskCategory` | Authenticated |
| server/server.go:1274 | `POST /api/tasks/category/batch` | `s.updateTasksCategoryBatch` | Authenticated |
| server/server.go:1275 | `GET /api/task-templates` | `s.pgListTaskTemplates` | Authenticated |
| server/server.go:1276 | `POST /api/task-templates` | `s.pgCreateTaskTemplate` | Authenticated |
| server/server.go:1277 | `PATCH /api/task-templates/{id}` | `s.pgUpdateTaskTemplate` | Authenticated |
| server/server.go:1278 | `DELETE /api/task-templates/{id}` | `s.pgDeleteTaskTemplate` | Authenticated |
| server/server.go:1279 | `GET /api/tasks/{id}` | `s.getTask` | Authenticated |
| server/server.go:1280 | `GET /api/tasks/{id}/outcome` | `s.taskOutcome` | Authenticated |
| server/server.go:1281 | `GET /api/tasks/{id}/egress` | `s.taskEgress` | Authenticated |
| server/server.go:1282 | `GET /api/tasks/{id}/jepa` | `s.taskJepa` | Authenticated |
| server/server.go:1283 | `GET /api/jepa/status` | `s.jepaStatus` | Authenticated |
| server/server.go:1284 | `GET /api/tasks/{id}/lessons` | `s.taskLessons` | Authenticated |
| server/server.go:1285 | `GET /api/tasks/{id}/dreamer/candidates` | `s.taskDreamerCandidates` | Authenticated |
| server/server.go:1286 | `GET /api/tasks/{id}/dreamer/settings` | `s.taskDreamerSettings` | Authenticated |
| server/server.go:1287 | `PUT /api/tasks/{id}/dreamer/settings` | `s.taskDreamerSettings` | Authenticated |
| server/server.go:1288 | `POST /api/tasks/{id}/lessons/extract` | `s.extractTaskLessons` | Authenticated |
| server/server.go:1289 | `PATCH /api/tasks/{id}` | `s.updateTaskMetadata` | Authenticated |
| server/server.go:1290 | `PATCH /api/tasks/{id}/category` | `s.updateTaskCategory` | Authenticated |
| server/server.go:1292 | `GET /api/tasks/{id}/intercept-rules` | `s.taskInterceptListRules` | Authenticated |
| server/server.go:1293 | `POST /api/tasks/{id}/intercept-rules` | `s.taskInterceptCreateRule` | Authenticated |
| server/server.go:1294 | `PUT /api/tasks/{id}/intercept-rules/{rid}` | `s.taskInterceptUpdateRule` | Authenticated |
| server/server.go:1295 | `DELETE /api/tasks/{id}/intercept-rules/{rid}` | `s.taskInterceptDeleteRule` | Authenticated |
| server/server.go:1296 | `POST /api/tasks/{id}/intercept-rules/{rid}/toggle` | `s.taskInterceptToggleRule` | Authenticated |
| server/server.go:1297 | `GET /api/tasks/{id}/target-pins` | `s.taskListTargetPins` | Authenticated |
| server/server.go:1298 | `POST /api/tasks/{id}/target-pins/{pid}/revoke` | `s.taskRevokeTargetPin` | Authenticated |
| server/server.go:1299 | `POST /api/tasks/control/batch` | `s.controlTasksBatch` | Authenticated |
| server/server.go:1300 | `GET /api/task-archives` | `s.listTaskArchives` | Authenticated |
| server/server.go:1301 | `GET /api/task-archives/{id}` | `s.getTaskArchive` | Authenticated |
| server/server.go:1302 | `GET /api/tasks/{id}/credentials` | `s.listTaskCredentials` | Authenticated |
| server/server.go:1303 | `POST /api/tasks/{id}/credentials` | `s.addTaskCredential` | Authenticated |
| server/server.go:1304 | `DELETE /api/tasks/{id}/credentials/{cid}` | `s.deleteTaskCredential` | Authenticated |
| server/server.go:1305 | `POST /api/tasks/{id}/archive` | `s.queueTaskArchive` | Authenticated |
| server/server.go:1306 | `POST /api/tasks/archive/batch` | `s.queueTaskArchivesBatch` | Authenticated |
| server/server.go:1307 | `POST /api/task-archives/{id}/restore` | `s.queueTaskArchiveRestore` | Authenticated |
| server/server.go:1308 | `POST /api/task-archives/restore/batch` | `s.restoreTaskArchivesBatch` | Authenticated |
| server/server.go:1309 | `DELETE /api/task-archives/{id}` | `s.queueTaskArchiveDelete` | Authenticated |
| server/server.go:1310 | `POST /api/task-archives/delete/batch` | `s.deleteTaskArchivesBatch` | Authenticated |
| server/server.go:1311 | `GET /api/tasks/{id}/coverage` | `s.taskCoverage` | Authenticated |
| server/server.go:1312 | `GET /api/tasks/{id}/coverage/frontier` | `s.taskCoverageFrontier` | Authenticated |
| server/server.go:1313 | `POST /api/tasks/{id}/coverage/waive` | `s.waiveTaskCoverageFrontier` | Authenticated |
| server/server.go:1314 | `GET /api/tasks/{id}/coverage-graph` | `s.taskCoverageGraph` | Authenticated |
| server/server.go:1315 | `GET /api/tasks/{id}/asset-refs` | `s.taskAssetRefs` | Authenticated |
| server/server.go:1316 | `POST /api/tasks/{id}/assets` | `s.attachTaskAssets` | Authenticated |
| server/server.go:1317 | `DELETE /api/tasks/{id}/assets/{assetID}` | `s.detachTaskAsset` | Authenticated |
| server/server.go:1318 | `GET /api/tasks/{id}/intent-assets` | `s.taskIntentAssets` | Authenticated |
| server/server.go:1321 | `GET /api/workspace/list` | `s.wsList` | Authenticated |
| server/server.go:1322 | `GET /api/workspace/read` | `s.wsRead` | Authenticated |
| server/server.go:1323 | `POST /api/workspace/write` | `s.wsWrite` | Authenticated |
| server/server.go:1324 | `POST /api/workspace/mkdir` | `s.wsMkdir` | Authenticated |
| server/server.go:1325 | `DELETE /api/workspace/delete` | `s.wsDelete` | Authenticated |
| server/server.go:1326 | `GET /api/workspace/download` | `s.wsDownload` | Authenticated |
| server/server.go:1327 | `POST /api/workspace/upload` | `s.wsUpload` | Authenticated |
| server/server.go:1328 | `GET /api/tasks/{id}/scope` | `s.taskScopeList` | Authenticated |
| server/server.go:1329 | `POST /api/tasks/{id}/scope` | `s.taskScopeAdd` | Authenticated |
| server/server.go:1330 | `GET /api/tasks/{id}/path-scope` | `s.taskPathScopeList` | Authenticated |
| server/server.go:1331 | `POST /api/tasks/{id}/path-scope` | `s.taskPathScopeAdd` | Authenticated |
| server/server.go:1332 | `DELETE /api/tasks/{id}/path-scope/{row}` | `s.taskPathScopeDelete` | Authenticated |
| server/server.go:1333 | `DELETE /api/tasks/{id}/scope/{sid}` | `s.taskScopeDelete` | Authenticated |
| server/server.go:1334 | `GET /api/tasks/{id}/goals` | `s.listGoals` | Authenticated |
| server/server.go:1335 | `POST /api/tasks/{id}/goals` | `s.addGoal` | Authenticated |
| server/server.go:1336 | `PATCH /api/tasks/{id}/goals/{gid}` | `s.editGoal` | Authenticated |
| server/server.go:1337 | `DELETE /api/tasks/{id}/goals/{gid}` | `s.deleteGoal` | Authenticated |
| server/server.go:1338 | `GET /api/tasks/{id}/constraints` | `s.listConstraints` | Authenticated |
| server/server.go:1339 | `POST /api/tasks/{id}/constraints` | `s.addConstraint` | Authenticated |
| server/server.go:1340 | `PATCH /api/tasks/{id}/constraints/{cid}` | `s.editConstraint` | Authenticated |
| server/server.go:1341 | `DELETE /api/tasks/{id}/constraints/{cid}` | `s.deleteConstraint` | Authenticated |
| server/server.go:1342 | `POST /api/tasks/{id}/control` | `s.control` | Authenticated |
| server/server.go:1343 | `POST /api/tasks/{id}/retarget` | `s.retargetTaskHandler` | Authenticated |
| server/server.go:1344 | `POST /api/tasks/{id}/extend` | `s.extendTaskHandler` | Authenticated |
| server/server.go:1345 | `DELETE /api/tasks/{id}/timeout` | `s.clearTaskTimeoutHandler` | Authenticated |
| server/server.go:1346 | `PUT /api/tasks/{id}/llm` | `s.updateTaskLLMProfiles` | Authenticated |
| server/server.go:1347 | `GET /api/tasks/{id}/llm/resolution` | `s.taskLLMResolutionHandler` | Authenticated |
| server/server.go:1348 | `POST /api/tasks/{id}/intents/{iid}/control` | `s.controlIntent` | Authenticated |
| server/server.go:1349 | `POST /api/tasks/{id}/intents/{iid}/messages` | `s.sendWorkerMessage` | Authenticated |
| server/server.go:1350 | `POST /api/tasks/{id}/intents/{iid}/rerun` | `s.rerunIntent` | Authenticated |
| server/server.go:1351 | `POST /api/tasks/{id}/intents/rerun-blocked` | `s.rerunBlocked` | Authenticated |
| server/server.go:1352 | `POST /api/active` | `s.setActive` | Authenticated |
| server/server.go:1354 | `GET /api/llm` | `s.getLLM` | Authenticated |
| server/server.go:1355 | `POST /api/llm` | `s.setLLM` | Authenticated |
| server/server.go:1356 | `POST /api/llm/test` | `s.testLLM` | Authenticated |
| server/server.go:1357 | `POST /api/llm/policy` | `s.previewLLMPolicy` | Authenticated |
| server/server.go:1360 | `GET /api/assets` | `s.listAssets` | Authenticated |
| server/server.go:1361 | `GET /api/assets/counts` | `s.assetCounts` | Authenticated |
| server/server.go:1362 | `POST /api/assets` | `s.insertAssets` | Authenticated |
| server/server.go:1363 | `DELETE /api/assets` | `s.deleteAssets` | Authenticated |
| server/server.go:1366 | `GET /api/companies` | `s.listCompanies` | Authenticated |
| server/server.go:1367 | `POST /api/companies` | `s.createCompany` | Authenticated |
| server/server.go:1368 | `GET /api/companies/{id}` | `s.getCompany` | Authenticated |
| server/server.go:1369 | `DELETE /api/companies/{id}` | `s.deleteCompany` | Authenticated |
| server/server.go:1370 | `POST /api/companies/{id}/scope` | `s.addCompanyScope` | Authenticated |
| server/server.go:1371 | `POST /api/companies/reattribute` | `s.reattribute` | Authenticated |
| server/server.go:1373 | `GET /api/exploration/frontier` | `s.frontier` | Authenticated |
| server/server.go:1374 | `GET /api/exploration/findings` | `s.findings` | Authenticated |
| server/server.go:1375 | `GET /api/exploration/findings/groups` | `s.findingGroups` | Authenticated |
| server/server.go:1376 | `GET /api/exploration/findings/asset-tree` | `s.findingAssetTree` | Authenticated |
| server/server.go:1377 | `GET /api/exploration/findings/stats` | `s.findingStats` | Authenticated |
| server/server.go:1378 | `GET /api/exploration/findings/export` | `s.findingsExport` | Authenticated |
| server/server.go:1380 | `GET /api/exploration/findings/{id}` | `s.getFinding` | Authenticated |
| server/server.go:1381 | `GET /api/exploration/findings/{id}/lineage` | `s.findingLineage` | Authenticated |
| server/server.go:1382 | `POST /api/exploration/findings/{id}/deepen` | `s.deepenFinding` | Authenticated |
| server/server.go:1383 | `GET /api/exploration/findings/{id}/retests` | `s.listFindingRetests` | Authenticated |
| server/server.go:1384 | `GET /api/exploration/findings/retests/active` | `s.listActiveFindingRetests` | Authenticated |
| server/server.go:1385 | `POST /api/exploration/findings/{id}/retests` | `s.startFindingRetest` | Authenticated |
| server/server.go:1386 | `PATCH /api/exploration/findings/{id}` | `s.patchFinding` | Authenticated |
| server/server.go:1387 | `POST /api/exploration/findings/bulk-status` | `s.bulkPatchFindingStatus` | Authenticated |
| server/server.go:1388 | `POST /api/exploration/findings/bulk-report-state` | `s.bulkPatchFindingReportState` | Authenticated |
| server/server.go:1389 | `DELETE /api/exploration/findings/{id}` | `s.deleteFinding` | Authenticated |
| server/server.go:1390 | `GET /api/exploration/intents` | `s.intents` | Authenticated |
| server/server.go:1391 | `GET /api/exploration/graph` | `s.explorationGraph` | Authenticated |
| server/server.go:1392 | `GET /api/exploration/nodes` | `s.explorationNodes` | Authenticated |
| server/server.go:1393 | `GET /api/exploration/activity` | `s.activity` | Authenticated |
| server/server.go:1394 | `GET /api/exploration/activity/history` | `s.activityHistory` | Authenticated |
| server/server.go:1395 | `GET /api/exploration/main-sessions` | `s.mainSessions` | Authenticated |
| server/server.go:1396 | `POST /api/exploration/main-session/new` | `s.newMainSession` | Authenticated |
| server/server.go:1397 | `GET /api/exploration/activity/stream` | `s.streamActivity` | Authenticated |
| server/server.go:1398 | `GET /api/exploration/activity/{seq}` | `s.activityDetail` | Authenticated |
| server/server.go:1399 | `GET /api/exploration/tokens` | `s.tokenStats` | Authenticated |
| server/server.go:1400 | `GET /api/tokens/daily` | `s.tokenDailyStats` | Authenticated |
| server/server.go:1401 | `GET /api/tokens/conversations` | `s.conversationTokens` | Authenticated |
| server/server.go:1402 | `GET /api/tokens/usage` | `s.pgUsageStats` | Authenticated |
| server/server.go:1404 | `GET /api/audit` | `s.getAudit` | Authenticated |
| server/server.go:1405 | `POST /api/gc` | `s.gc` | Authenticated |
| server/server.go:1406 | `GET /api/traffic` | `s.getTraffic` | Authenticated |
| server/server.go:1407 | `GET /api/traffic/hosts` | `s.getTrafficHosts` | Authenticated |
| server/server.go:1408 | `DELETE /api/traffic` | `s.deleteTraffic` | Authenticated |
| server/server.go:1409 | `DELETE /api/traffic/hosts` | `s.deleteTrafficHosts` | Authenticated |
| server/server.go:1410 | `DELETE /api/traffic/all` | `s.deleteAllTraffic` | Authenticated |
| server/server.go:1411 | `POST /api/traffic/retention/run` | `s.pruneTrafficRetention` | Authenticated |
| server/server.go:1412 | `GET /api/traffic/exchange` | `s.getTrafficExchange` | Authenticated |
| server/server.go:1413 | `GET /api/traffic/stream` | `s.getTrafficStream` | Authenticated |
| server/server.go:1414 | `GET /api/traffic/blob` | `s.getTrafficBlob` | Authenticated |
| server/server.go:1415 | `POST /api/traffic/ingest` | `s.ingestTraffic` | Authenticated |
| server/server.go:1416 | `GET /api/traffic/sessions` | `s.listTrafficSessions` | Authenticated |
| server/server.go:1417 | `POST /api/traffic/sessions` | `s.upsertTrafficSession` | Authenticated |
| server/server.go:1418 | `DELETE /api/traffic/sessions/{label}` | `s.deleteTrafficSession` | Authenticated |
| server/server.go:1419 | `DELETE /api/traffic/sessions` | `s.clearTrafficSessions` | Authenticated |
| server/server.go:1420 | `POST /api/traffic/replay` | `s.replayTraffic` | Authenticated |
| server/server.go:1421 | `POST /api/traffic/import/har` | `s.importTrafficHAR` | Authenticated |
| server/server.go:1422 | `GET /api/traffic/export/har` | `s.exportTrafficHAR` | Authenticated |
| server/server.go:1423 | `GET /api/commands` | `s.pgListCommands` | Authenticated |
| server/server.go:1424 | `GET /api/commands/stats` | `s.pgToolStats` | Authenticated |
| server/server.go:1425 | `GET /api/llm/records` | `s.pgListLLMRecords` | Authenticated |
| server/server.go:1426 | `GET /api/llm/context/summary` | `s.pgLLMContextSummary` | Authenticated |
| server/server.go:1427 | `DELETE /api/llm/records` | `s.pgDeleteLLMRecords` | Authenticated |
| server/server.go:1428 | `GET /api/llm/records/tasks` | `s.pgLLMTasks` | Authenticated |
| server/server.go:1429 | `GET /api/llm/records/by-model` | `s.pgTokenByModel` | Authenticated |
| server/server.go:1430 | `GET /api/llm/records/{id}` | `s.pgGetLLMRecord` | Authenticated |
| server/server.go:1431 | `GET /api/settings/dnslog` | `s.getDNSLog` | Authenticated |
| server/server.go:1432 | `PUT /api/settings/dnslog` | `s.putDNSLog` | Authenticated |
| server/server.go:1433 | `POST /api/settings/dnslog/test` | `s.testDNSLog` | Authenticated |
| server/server.go:1434 | `GET /api/settings/ssrf-verification` | `s.getSSRFVerification` | Authenticated |
| server/server.go:1435 | `PUT /api/settings/ssrf-verification` | `s.putSSRFVerification` | Authenticated |
| server/server.go:1436 | `GET /api/settings` | `s.getSettings` | Authenticated |
| server/server.go:1437 | `PUT /api/settings` | `s.putSettings` | Authenticated |
| server/server.go:1438 | `GET /api/settings/noise` | `s.noiseStatus` | Authenticated |
| server/server.go:1441 | `GET /api/notify/meta` | `s.notifyMeta` | Authenticated |
| server/server.go:1442 | `GET /api/notify/channels` | `s.notifyListChannels` | Authenticated |
| server/server.go:1443 | `POST /api/notify/channels` | `s.notifyCreateChannel` | Authenticated |
| server/server.go:1444 | `PATCH /api/notify/channels/{id}` | `s.notifyUpdateChannel` | Authenticated |
| server/server.go:1445 | `DELETE /api/notify/channels/{id}` | `s.notifyDeleteChannel` | Authenticated |
| server/server.go:1446 | `POST /api/notify/channels/{id}/test` | `s.notifyTestChannel` | Authenticated |
| server/server.go:1447 | `GET /api/notify/deliveries` | `s.notifyListDeliveries` | Authenticated |
| server/server.go:1448 | `POST /api/notify/deliveries/{id}/retry` | `s.notifyRetryDelivery` | Authenticated |
| server/server.go:1450 | `GET /api/chat-bridges` | `s.chatBridgeList` | Authenticated |
| server/server.go:1451 | `PUT /api/chat-bridges/{kind}` | `s.chatBridgeSave` | Authenticated |
| server/server.go:1452 | `POST /api/chat-bridges/{kind}/test` | `s.chatBridgeTest` | Authenticated |
| server/server.go:1453 | `POST /api/settings/web-search/test` | `s.testWebSearch` | Authenticated |
| server/server.go:1454 | `POST /api/settings/global-proxy/test` | `s.testGlobalProxy` | Authenticated |
| server/server.go:1455 | `GET /api/report` | `s.getReport` | Authenticated |
| server/server.go:1456 | `GET /api/chat/mentions` | `s.searchChatMentions` | Authenticated |
| server/server.go:1457 | `POST /api/chat` | `s.chat` | Authenticated |
| server/server.go:1458 | `GET /api/sandbox/worker-memory-profiles` | `s.getWorkerMemoryProfiles` | Authenticated |
| server/server.go:1459 | `POST /api/chat/upload` | `s.chatUpload` | Authenticated |
| server/server.go:1460 | `POST /api/uploads/init` | `s.chunkUploadInit` | Authenticated |
| server/server.go:1461 | `GET /api/uploads/{id}` | `s.chunkUploadStatus` | Authenticated |
| server/server.go:1462 | `PUT /api/uploads/{id}/chunks/{index}` | `s.chunkUploadPut` | Authenticated |
| server/server.go:1463 | `POST /api/uploads/{id}/chunks/{index}` | `s.chunkUploadPut` | Authenticated |
| server/server.go:1464 | `POST /api/uploads/{id}/complete` | `s.chunkUploadComplete` | Authenticated |
| server/server.go:1465 | `DELETE /api/uploads/{id}` | `s.chunkUploadCancel` | Authenticated |
| server/server.go:1466 | `GET /api/tasks/{id}/chat/status` | `s.taskChatStatus` | Authenticated |
| server/server.go:1467 | `POST /api/tasks/{id}/chat/stop` | `s.stopChat` | Authenticated |
| server/server.go:1470 | `DELETE /api/tasks/{id}` | `s.pgDeleteTask` | Authenticated |
| server/server.go:1473 | `GET /api/conversations` | `s.pgListConversations` | Authenticated |
| server/server.go:1474 | `POST /api/conversations` | `s.pgCreateConversation` | Authenticated |
| server/server.go:1475 | `POST /api/conversations/delete/batch` | `s.pgDeleteConversationsBatch` | Authenticated |
| server/server.go:1476 | `PATCH /api/conversations/{id}` | `s.pgRenameConversation` | Authenticated |
| server/server.go:1477 | `PATCH /api/conversations/{id}/profile` | `s.pgUpdateConversation` | Authenticated |
| server/server.go:1478 | `DELETE /api/conversations/{id}` | `s.pgDeleteConversation` | Authenticated |
| server/server.go:1479 | `GET /api/conversations/{id}/messages` | `s.pgConversationMessages` | Authenticated |
| server/server.go:1480 | `POST /api/conversations/{id}/messages` | `s.pgSendConversationMessage` | Authenticated |
| server/server.go:1481 | `POST /api/conversations/{id}/stop` | `s.pgStopConversation` | Authenticated |
| server/server.go:1482 | `GET /api/conversations/{id}/messages/{seq}` | `s.pgConversationMsgDetail` | Authenticated |
| server/server.go:1483 | `GET /api/conversations/{id}/target-pins` | `s.convListTargetPins` | Authenticated |
| server/server.go:1484 | `POST /api/conversations/{id}/target-pins/{pid}/revoke` | `s.convRevokeTargetPin` | Authenticated |
| server/server.go:1486 | `GET /api/agents` | `s.pgListAgents` | Authenticated |
| server/server.go:1487 | `POST /api/agents` | `s.pgCreateAgent` | Authenticated |
| server/server.go:1488 | `GET /api/agents/{key}` | `s.pgGetAgent` | Authenticated |
| server/server.go:1489 | `PATCH /api/agents/{key}` | `s.pgUpdateAgent` | Authenticated |
| server/server.go:1490 | `DELETE /api/agents/{key}` | `s.pgDeleteAgent` | Authenticated |
| server/server.go:1491 | `PUT /api/agents/{key}/config` | `s.pgSaveAgentConfig` | Authenticated |
| server/server.go:1492 | `PUT /api/agents/{key}/prompt` | `s.pgSavePrompt` | Authenticated |
| server/server.go:1493 | `POST /api/agents/{key}/prompt/reset` | `s.pgResetPrompt` | Authenticated |
| server/server.go:1494 | `PUT /api/agents/{key}/wrapup` | `s.pgSaveWrapup` | Authenticated |
| server/server.go:1495 | `POST /api/agents/{key}/wrapup/reset` | `s.pgResetWrapup` | Authenticated |
| server/server.go:1496 | `PUT /api/agents/{key}/wrapup/task-timeout` | `s.pgSaveTaskTimeoutWrapup` | Authenticated |
| server/server.go:1497 | `POST /api/agents/{key}/wrapup/task-timeout/reset` | `s.pgResetTaskTimeoutWrapup` | Authenticated |
| server/server.go:1498 | `GET /api/agents/{key}/triggers` | `s.pgListTriggers` | Authenticated |
| server/server.go:1499 | `POST /api/agents/{key}/triggers` | `s.pgCreateTrigger` | Authenticated |
| server/server.go:1500 | `PATCH /api/triggers/{id}` | `s.pgUpdateTrigger` | Authenticated |
| server/server.go:1501 | `DELETE /api/triggers/{id}` | `s.pgDeleteTrigger` | Authenticated |
| server/server.go:1502 | `GET /api/agents/{key}/prompts` | `s.pgListPromptVersions` | Authenticated |
| server/server.go:1503 | `GET /api/agents/{key}/variables` | `s.pgPromptVars` | Authenticated |
| server/server.go:1504 | `POST /api/agents/{key}/prompt/preview` | `s.pgPreviewPrompt` | Authenticated |
| server/server.go:1505 | `GET /api/agents/{key}/visibility` | `s.pgGetAgentVisibility` | Authenticated |
| server/server.go:1506 | `PUT /api/agents/{key}/visibility` | `s.pgSetAgentVisibility` | Authenticated |
| server/server.go:1508 | `GET /api/tools` | `s.pgListTools` | Authenticated |
| server/server.go:1509 | `PUT /api/tools/{key}` | `s.pgUpdateTool` | Authenticated |
| server/server.go:1510 | `POST /api/tools/custom` | `s.pgCreateCustomTool` | Authenticated |
| server/server.go:1511 | `POST /api/tools/custom/test` | `s.pgTestCustomTool` | Authenticated |
| server/server.go:1512 | `PUT /api/tools/custom/{key}` | `s.pgUpdateCustomTool` | Authenticated |
| server/server.go:1513 | `DELETE /api/tools/custom/{key}` | `s.pgDeleteCustomTool` | Authenticated |
| server/server.go:1514 | `POST /api/settings/python/detect` | `s.pgDetectPython` | Authenticated |
| server/server.go:1515 | `POST /api/tools/{key}/reset` | `s.pgResetTool` | Authenticated |
| server/server.go:1517 | `GET /api/mcp` | `s.pgListMCP` | Authenticated |
| server/server.go:1518 | `POST /api/mcp` | `s.pgSaveMCP` | Authenticated |
| server/server.go:1519 | `DELETE /api/mcp/{id}` | `s.pgDeleteMCP` | Authenticated |
| server/server.go:1520 | `GET /api/mcp/{id}/tools` | `s.pgMCPTools` | Authenticated |
| server/server.go:1521 | `POST /api/mcp/{id}/refresh` | `s.pgRefreshMCP` | Authenticated |
| server/server.go:1523 | `GET /api/sync/scopesentry/status` | `s.syncSSStatus` | Authenticated |
| server/server.go:1524 | `POST /api/sync/scopesentry/datasource` | `s.syncSSDatasource` | Authenticated |
| server/server.go:1525 | `GET /api/sync/scopesentry/projects` | `s.syncSSProjects` | Authenticated |
| server/server.go:1526 | `GET /api/sync/scopesentry/tasks` | `s.syncSSTasks` | Authenticated |
| server/server.go:1527 | `POST /api/sync/scopesentry/sync` | `s.syncSSRun` | Authenticated |
| server/server.go:1529 | `GET /api/skills` | `s.fsListSkills` | Authenticated |
| server/server.go:1530 | `POST /api/skills` | `s.fsCreateSkill` | Authenticated |
| server/server.go:1531 | `POST /api/skills/upload` | `s.fsUploadSkill` | Authenticated |
| server/server.go:1532 | `DELETE /api/skills/{name}` | `s.fsDeleteSkill` | Authenticated |
| server/server.go:1533 | `GET /api/skills/missing` | `s.fsMissingSkills` | Authenticated |
| server/server.go:1534 | `GET /api/skills/{name}/usage` | `s.fsSkillUsage` | Authenticated |
| server/server.go:1535 | `PUT /api/skills/{name}/meta` | `s.fsUpdateSkillMeta` | Authenticated |
| server/server.go:1536 | `POST /api/skills/{name}/dirs` | `s.fsCreateDir` | Authenticated |
| server/server.go:1537 | `GET /api/skills/{name}/files` | `s.fsListFiles` | Authenticated |
| server/server.go:1539 | `GET /api/skills/{name}/files/{file...}` | `s.fsReadFile` | Authenticated |
| server/server.go:1540 | `PUT /api/skills/{name}/files/{file...}` | `s.fsWriteFile` | Authenticated |
| server/server.go:1541 | `DELETE /api/skills/{name}/files/{file...}` | `s.fsDeletePath` | Authenticated |
| server/server.go:1543 | `GET /api/visibility/{kind}/{id}` | `s.pgResourceVisibility` | Authenticated |
| server/server.go:1544 | `POST /api/visibility/toggle` | `s.pgToggleVisibility` | Authenticated |
| server/server.go:1546 | `GET /api/visibility/skill/{name}` | `s.pgSkillVisibility` | Authenticated |
| server/server.go:1547 | `POST /api/visibility/skill/toggle` | `s.pgToggleSkillVisibility` | Authenticated |
| server/server.go:1549 | `GET /api/llm/profiles` | `s.pgListProfiles` | Authenticated |
| server/server.go:1550 | `POST /api/llm/profiles` | `s.pgSaveProfile` | Authenticated |
| server/server.go:1551 | `DELETE /api/llm/profiles/{id}` | `s.pgDeleteProfile` | Authenticated |
| server/server.go:1552 | `POST /api/llm/profiles/active` | `s.pgActivateProfile` | Authenticated |
| server/server.go:1553 | `POST /api/llm/profiles/reload` | `s.pgReloadActiveProfile` | Authenticated |
| server/server.go:1554 | `GET /api/llm/retry-policy` | `s.pgGetLLMRetryPolicy` | Authenticated |
| server/server.go:1555 | `POST /api/llm/retry-policy` | `s.pgSaveLLMRetryPolicy` | Authenticated |
| server/server.go:1556 | `GET /api/llm/pool` | `s.pgLLMPoolStatus` | Authenticated |
| server/server.go:1557 | `POST /api/llm/pool/reset` | `s.pgLLMPoolReset` | Authenticated |
| server/server.go:1558 | `POST /api/llm/models` | `s.pgListModels` | Authenticated |
| server/server.go:1561 | `GET /api/intercept/rules` | `s.interceptListRules` | Authenticated |
| server/server.go:1562 | `POST /api/intercept/rules` | `s.interceptCreateRule` | Authenticated |
| server/server.go:1563 | `PUT /api/intercept/rules/{id}` | `s.interceptUpdateRule` | Authenticated |
| server/server.go:1564 | `DELETE /api/intercept/rules/{id}` | `s.interceptDeleteRule` | Authenticated |
| server/server.go:1565 | `POST /api/intercept/rules/{id}/toggle` | `s.interceptToggleRule` | Authenticated |
| server/server.go:1568 | `GET /api/traffic/rewrite-rules` | `s.rewriteListRules` | Authenticated |
| server/server.go:1569 | `POST /api/traffic/rewrite-rules` | `s.rewriteCreateRule` | Authenticated |
| server/server.go:1570 | `PUT /api/traffic/rewrite-rules/{id}` | `s.rewriteUpdateRule` | Authenticated |
| server/server.go:1571 | `DELETE /api/traffic/rewrite-rules/{id}` | `s.rewriteDeleteRule` | Authenticated |
| server/server.go:1572 | `POST /api/traffic/rewrite-rules/{id}/toggle` | `s.rewriteToggleRule` | Authenticated |
| server/server.go:1575 | `GET /api/proxy-pool` | `s.proxyPoolList` | Authenticated |
| server/server.go:1576 | `POST /api/proxy-pool` | `s.proxyPoolCreate` | Authenticated |
| server/server.go:1577 | `PATCH /api/proxy-pool/{id}` | `s.proxyPoolUpdate` | Authenticated |
| server/server.go:1578 | `DELETE /api/proxy-pool/{id}` | `s.proxyPoolDelete` | Authenticated |
| server/server.go:1579 | `POST /api/proxy-pool/{id}/activate` | `s.proxyPoolActivate` | Authenticated |
| server/server.go:1580 | `POST /api/proxy-pool/{id}/check` | `s.proxyPoolCheck` | Authenticated |
| server/server.go:1583 | `GET /api/traffic/hooks` | `s.tamperListHooks` | Authenticated |
| server/server.go:1584 | `POST /api/traffic/hooks` | `s.tamperCreateHook` | Authenticated |
| server/server.go:1585 | `PUT /api/traffic/hooks/{id}` | `s.tamperUpdateHook` | Authenticated |
| server/server.go:1586 | `DELETE /api/traffic/hooks/{id}` | `s.tamperDeleteHook` | Authenticated |
| server/server.go:1587 | `POST /api/traffic/hooks/{id}/toggle` | `s.tamperToggleHook` | Authenticated |
| server/server.go:1588 | `GET /api/traffic/hooks/{id}/versions` | `s.tamperListHookVersions` | Authenticated |
| server/server.go:1589 | `POST /api/traffic/hooks/{id}/rollback` | `s.tamperRollbackHook` | Authenticated |
| server/server.go:1590 | `POST /api/traffic/hooks/dry-run` | `s.tamperDryRunHook` | Authenticated |
| server/server.go:1593 | `GET /api/asset-intercept/rules` | `s.assetInterceptListRules` | Authenticated |
| server/server.go:1594 | `POST /api/asset-intercept/rules` | `s.assetInterceptCreateRule` | Authenticated |
| server/server.go:1595 | `PUT /api/asset-intercept/rules/{id}` | `s.assetInterceptUpdateRule` | Authenticated |
| server/server.go:1596 | `DELETE /api/asset-intercept/rules/{id}` | `s.assetInterceptDeleteRule` | Authenticated |
| server/server.go:1597 | `POST /api/asset-intercept/rules/{id}/toggle` | `s.assetInterceptToggleRule` | Authenticated |
| server/server.go:1599 | `GET /api/intercept/pending` | `s.interceptListPending` | Authenticated |
| server/server.go:1600 | `GET /api/intercept/pending/count` | `s.interceptPendingCount` | Authenticated |
| server/server.go:1601 | `GET /api/intercept/pending/{id}` | `s.interceptGetOne` | Authenticated |
| server/server.go:1602 | `POST /api/intercept/pending/{id}/decide` | `s.interceptDecide` | Authenticated |
| server/server.go:1603 | `POST /api/intercept/pending/batch-decide` | `s.interceptBatchDecide` | Authenticated |
| server/server.go:1604 | `POST /api/intercept/pending/{id}/always-allow` | `s.interceptAlwaysAllow` | Authenticated |
| server/server.go:1605 | `GET /api/intercept/history` | `s.interceptHistory` | Authenticated |
| server/server.go:1606 | `GET /api/intercept/history/{id}` | `s.interceptDetail` | Authenticated |
| server/server.go:1607 | `GET /api/intercept/history/{id}/execution` | `s.interceptExecution` | Authenticated |
| server/server.go:1608 | `GET /api/intercept/task/{taskID}` | `s.interceptListTaskItems` | Authenticated |
| server/server.go:1609 | `GET /api/intercept/task/{taskID}/pending-summary` | `s.interceptTaskPendingSummary` | Authenticated |
| server/server.go:1610 | `GET /api/intercept/tool-config` | `s.interceptGetToolConfig` | Authenticated |
| server/server.go:1611 | `PUT /api/intercept/tool-config` | `s.interceptSetToolConfig` | Authenticated |
| server/server.go:1612 | `GET /api/target-gate/exemptions` | `s.targetGateGetExemptions` | Authenticated |
| server/server.go:1613 | `PUT /api/target-gate/exemptions` | `s.targetGateSetExemptions` | Authenticated |
| server/server.go:1614 | `GET /api/target-gate/exemptions/history` | `s.targetGateExemptionHistory` | Authenticated |
| server/server.go:1615 | `GET /api/target-gate/posture` | `s.targetGatePosture` | Authenticated |
| server/server.go:1616 | `GET /api/intercept/judge` | `s.interceptGetJudgeConfig` | Authenticated |
| server/server.go:1617 | `PUT /api/intercept/judge` | `s.interceptSetJudgeConfig` | Authenticated |
| server/server.go:1618 | `GET /api/intercept/judge/usage` | `s.interceptJudgeUsage` | Authenticated |
| server/sharedbrowser_api.go:26 | `GET /api/browser/status` | `s.browserStatus` | Authenticated |
| server/sharedbrowser_api.go:27 | `GET /api/browser/stream` | `s.browserStream` | Authenticated |
| server/sharedbrowser_api.go:28 | `POST /api/browser/start` | `s.browserStart` | Authenticated |
| server/sharedbrowser_api.go:29 | `POST /api/browser/control` | `s.browserControl` | Authenticated |
| server/sharedbrowser_api.go:30 | `POST /api/browser/input` | `s.browserInput` | Authenticated |
| server/finding_traffic.go:180 | `s.handle(mux, "GET "+base, perm.Authenticated, s.getFindingTraffic)` | dynamic / inspect | Authenticated |
| server/finding_traffic.go:181 | `s.handle(mux, "POST "+base, perm.Authenticated, s.bindFindingTraffic)` | dynamic / inspect | Authenticated |
| server/finding_traffic.go:182 | `s.handle(mux, "PATCH "+base+"/{binding_id}", perm.Authenticated, s.editFindingTraffic)` | dynamic / inspect | Authenticated |
| server/finding_traffic.go:183 | `s.handle(mux, "DELETE "+base+"/{binding_id}", perm.Authenticated, s.editFindingTraffic)` | dynamic / inspect | Authenticated |
| server/finding_traffic.go:184 | `s.handle(mux, "PUT "+base+"/order", perm.Authenticated, s.editFindingTraffic)` | dynamic / inspect | Authenticated |
| server/finding_traffic.go:185 | `s.handle(mux, "GET "+base+"/{binding_id}", perm.Authenticated, s.getFindingTrafficDetail)` | dynamic / inspect | Authenticated |
| server/finding_traffic.go:186 | `s.handle(mux, "GET "+base+"/{binding_id}/body", perm.Authenticated, s.getFindingTrafficBody)` | dynamic / inspect | Authenticated |
| server/side_questions.go:277 | `s.handle(mux, method+" "+route.path+"/side-questions", perm.Authenticated, func(w http.ResponseWriter, r *http.Request) {` | dynamic / inspect | Authenticated |
| server/side_questions.go:285 | `GET /api/side-questions/{requestID}/events` | `s.sideEvents` | Authenticated |
| server/side_questions.go:286 | `POST /api/side-questions/{requestID}/cancel` | `s.cancelSideRequest` | Authenticated |

## Route groups visible in source

- Authentication and current principal; health/readiness, stats and logs.
- Task lifecycle, categories/templates, task archives, credentials, coverage, goals, constraints, scope/path scope, retargeting, LLM assignment, intent control and worker messaging.
- Workspace file operations and uploads/chunked uploads.
- LLM configuration, profiles, retry policy, provider pool, model discovery, records and token accounting.
- Company and asset inventory; exploration frontier, graph, nodes, activity, findings, finding groups/tree/stats/export, retests and traffic evidence bindings.
- Traffic exchange retrieval, stream/blob access, ingest, sessions, replay, HAR import/export, retention and deletion.
- Agent registry/config/prompts/wrap-up/triggers/visibility; tool configuration/custom tools; MCP configuration and discovery; skill filesystem operations.
- Interception rules, pending approval queue, decision history, execution detail, target gate exemptions/posture and judge configuration.
- Proxy pool, traffic rewrite rules and traffic hooks.
- Notifications and delivery retry; chat bridges; conversations/messages; browser control/stream.
- Settings, DNS-log and SSRF verification settings, web-search/global-proxy checks, report retrieval, side questions, audit and garbage collection.

## Integration consequences

1. Preserve method, path, status codes, authentication/permission semantics, streaming behavior, request limits, pagination, and side effects.
2. Do not expose ARTEX's authenticated API to the browser or AEGIS without a service credential boundary. AEGIS should use a dedicated least-privilege service identity and adapter.
3. Route names alone do not constitute a stable integration contract. For every route, inspect handler implementation, DTOs, database calls, streaming format, authorization checks, and error behavior.
4. Helper-generated routes and WebSocket/SSE/proxy routes must be separately inventoried; a static grep of `s.handle` is not sufficient.
5. Native ARTEX API and UI should remain operational even when AEGIS is unavailable.

## Verification status

- [x] Extracted route registration declarations from the pinned source snapshot.
- [ ] Expand dynamic route patterns to concrete methods and paths.
- [ ] Record request/response DTOs and error/status schemas for every route.
- [ ] Identify routes consumed by the native frontend and internal integrations.
- [ ] Contract-test authentication, permission, streaming, upload, cancellation and failure semantics.


## AST-derived handler contract extraction (exact pinned source)

An automated Go AST extractor was run against the pinned checkout: [workflow run](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507677828), [JSON artifact](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507677828/artifacts/18139007347), artifact digest `sha256:a86a990b139d5cb3a7a4774a9f8c63a164bab55e5330953f6813492d9b0dab47`.

Results:
- **342** registrations through the permission-enforcing `s.handle` wrapper.
- **337** unique handler methods; all 337 resolve to a source declaration (no missing handlers).
- **335** literal/static route patterns and **7** dynamic route expressions.
- Permission counts: **335 authenticated**, **7 public**.
- **56** route registrations expose a request type or request struct through the extractor; **8** named DTOs have their struct fields separately enumerated. Inline request struct definitions are retained in `request_types`.
- Query/path parameter reads found in **146** routes.
- Response/status expressions found in 332/333 routes (raw AST expressions, not a normalized status-code contract).
- Direct DB-like calls found in 193 handlers; file-I/O-like calls in 29.
- 2 handlers contain direct Go statements; 26 have stream-related indicators.

**Count reconciliation:** the earlier 343 count included the root SPA fallback `root.HandleFunc("/")` in addition to the 342 `s.handle` API routes. `root.Handle("/api/", api)` is an outer mux mount, not a separate API handler. The 342 count is the permission-enforced API route inventory; the root fallback is not an API endpoint. The 342 routes are 328 in `server/server.go` plus 14 in helper files (`finding_traffic.go` 7, `sharedbrowser_api.go` 5, `side_questions.go` 2).

**Limitations:** AST extraction is a static inventory, not execution or full semantic review. It does not reliably resolve every imported request type, every indirect helper side effect, all database transactions, all response DTOs, status-code branches or cancellation semantics. The request/response and side-effect contracts still need handler-by-handler review; do not treat this artifact as complete API parity.

## AST extractor reconciliation — 2026-12-29

The latest exact-pin extraction completed in [AEGIS run #5](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507971322); machine-readable artifact: [artex-handler-contracts](https://github.com/tanvirahmedcs/AEGIS-AI/actions/runs/52507971322/artifacts/18139940006).

- 342 parsed route registrations: 335 static patterns and 7 dynamic expressions.
- 337 unique handler symbols; 337/337 resolve to a source declaration; no missing symbols among parsed entries.
- Permission expressions: 335 authenticated and 7 public.
- Method counts: GET 143, POST 118, DELETE 37, PUT 24, PATCH 13.
- Request-type hints on 56 routes; 81 request fields explicitly extracted from 8 route handlers.
- Query/path parameter reads on 146 routes (228 reads).
- Response-expression hints on 333 routes (1,332 expressions); status-expression hints on 332 routes (998 expressions).
- DB-like call references on 193 routes (385 references); file-I/O references on 29 routes (83 references).
- Two async markers and three streaming candidates after fixing a false-positive substring heuristic.

This AST report is a static syntax index, not a semantic contract. It does not establish full DTO validation, normalized response schemas, transaction boundaries, indirect side effects, object/tenant authorization, or complete SSE event/reconnect/cancel behavior. The earlier 343 total HTTP route-entry count is reconciled: 342 permission-wrapped API registrations plus one SPA fallback route outside the API permission wrapper. The AST artifact covers the 342 API registrations.
