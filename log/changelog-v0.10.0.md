# ScopeWeaver v0.10.0 — Approval history, provider timeouts and archive recovery

[English](#english) · [한국어](#한국어) · [简体中文](#简体中文) · [繁體中文](#繁體中文) · [日本語](#日本語) · [Español](#español)

## English

- Search approvals, see who made each decision and export matches to CSV or JSON. Exports may contain sensitive parameters and results. The dashboard guides setup and the task list fits narrow screens. [#134] [#136]
- Anthropic-format requests can mark conversation history for temporary provider caching. Gateways may ignore the marker. A write can cost extra if the conversation ends before reuse. Live savings were not measured. [#129]
- Response headers and blocked reads each have a 300-second default timeout. Set `SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS` or `SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS` to `0` to disable that limit. Failover is possible before the first event. Primary model calls use the remaining budget with a one-second minimum. Incomplete calls are discarded on interruption. [#130] [#131]
- Archive restore reserves IDs and advances the affected PostgreSQL sequences. Writes to those tables may wait. If a scope ID belongs to a different task, the restore rolls back. [#132]
- Updated the multilingual site, configuration names, proxy handling and frontend lockfile. Legacy configuration names remain available as fallbacks. [#119] [#121] [#122] [#127] [#133]

## 한국어

- 승인 기록을 검색하고 누가 결정했는지 확인할 수 있습니다. 검색 결과를 CSV나 JSON으로 내보낼 때는 민감한 매개변수와 결과가 포함될 수 있으니 주의하세요. 대시보드에 초기 설정 안내를 추가하고 좁은 화면에서도 작업 목록을 보기 쉽게 바꿨습니다. [#134] [#136]
- Anthropic 형식 요청에서 공급자에게 지금까지의 대화를 잠시 캐시하도록 요청할 수 있습니다. 호환 게이트웨이는 이 표시를 무시할 수 있습니다. 캐시를 다시 사용하기 전에 대화가 끝나면 저장 비용이 추가될 수 있습니다. 실제 절감액은 측정하지 않았습니다. [#129]
- 응답 헤더와 본문 읽기를 기다리는 제한 시간은 각각 기본 300초입니다. `SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS` 또는 `SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS`를 `0`으로 설정하면 해당 제한을 끕니다. 첫 이벤트를 전달하기 전에는 예비 프로필로 전환할 수 있습니다. 본 작업의 모델 호출에는 남은 시간을 적용하되 최소 1초를 줍니다. 수신 중단으로 완성되지 않은 호출은 폐기합니다. [#130] [#131]
- 아카이브를 복원할 때 ID를 확보하고 관련 PostgreSQL 시퀀스를 조정합니다. 해당 테이블에 쓰는 작업은 잠시 대기할 수 있습니다. 범위 ID가 다른 작업의 ID와 충돌하면 복원 전체를 되돌립니다. [#132]
- 다국어 사이트, 설정 이름, 프록시 처리 및 프런트엔드 의존성 잠금 파일을 업데이트했습니다. 새 설정 이름을 지정하지 않으면 기존 이름을 계속 사용할 수 있습니다. [#119] [#121] [#122] [#127] [#133]

## 简体中文

- 可以搜索审批记录、查看决策者，并将结果导出为 CSV 或 JSON。导出文件可能包含敏感参数和结果。仪表盘新增设置指南，任务列表适合窄屏显示。 [#134] [#136]
- Anthropic 格式的请求可以标记对话历史，供提供商临时缓存。兼容网关可能忽略标记。若对话在缓存复用前结束，写入缓存可能增加费用。未测量实际节省的费用。 [#129]
- 等待响应头和单次读取正文的默认超时时间均为 300 秒。将 `SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS` 或 `SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS` 设为 `0` 可关闭相应限制。首个事件传出前可切换到备用配置。主流程中的模型调用使用剩余时间，最短为 1 秒。中断时会丢弃未完成的调用。 [#130] [#131]
- 恢复归档时会预留 ID 并调整相关的 PostgreSQL 序列。对相关表的写入可能需要等待。如果范围 ID 属于其他任务，恢复操作会回滚。 [#132]
- 更新了多语言网站、配置名称、代理处理和前端依赖锁文件。未设置新名称时仍可使用旧配置名称。 [#119] [#121] [#122] [#127] [#133]

## 繁體中文

- 可搜尋核准紀錄、查看決策者，並將結果匯出為 CSV 或 JSON。匯出檔可能包含敏感參數和結果。儀表板新增設定指南，工作清單適合窄螢幕顯示。 [#134] [#136]
- Anthropic 格式的請求可標記對話記錄，供供應商暫時快取。相容閘道可能忽略標記。若對話在重複使用快取前結束，寫入快取可能會增加費用。未測量實際節省的費用。 [#129]
- 等待回應標頭與單次讀取本文的預設逾時時間均為 300 秒。將 `SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS` 或 `SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS` 設為 `0` 可關閉對應限制。傳遞第一個事件前可切換至備用設定檔。主要流程的模型呼叫使用剩餘時間，最短為 1 秒。中斷時會捨棄未完成的呼叫。 [#130] [#131]
- 還原封存時會預留 ID 並調整相關的 PostgreSQL 序列。寫入相關資料表可能需要等待。如果範圍 ID 屬於其他工作，還原操作會回復到開始前的狀態。 [#132]
- 更新多語言網站、設定名稱、代理伺服器處理方式及前端相依套件鎖定檔。未指定新名稱時仍可使用舊設定名稱。 [#119] [#121] [#122] [#127] [#133]

## 日本語

- 承認履歴を検索し、決定者を確認して、該当する記録を CSV または JSON で出力できます。出力には機密性の高いパラメーターや結果が含まれる場合があります。初期設定ガイドを追加し、狭い画面でもタスク一覧を見やすくしました。 [#134] [#136]
- Anthropic 形式のリクエストで、会話履歴を一時的にキャッシュするようプロバイダーに依頼できます。互換ゲートウェイはマーカーを無視する場合があります。再利用する前に会話が終了すると書き込み費用が増えることがあります。実際の削減額は測定していません。 [#129]
- 応答ヘッダーと本文の読み取りの待ち時間は既定で各 300 秒です。`SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS` または `SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS` を `0` にすると該当する制限を無効にできます。最初のイベントを渡す前なら予備のプロファイルに切り替えられます。通常のモデル呼び出しには残り時間を適用し、最低 1 秒を確保します。中断時に未完了の呼び出しは破棄します。 [#130] [#131]
- アーカイブの復元時に ID を確保し、関連する PostgreSQL シーケンスを調整します。対象テーブルへの書き込みが待機する場合があります。範囲 ID が別のタスクと衝突すると復元をロールバックします。 [#132]
- 多言語サイト、設定名、プロキシ処理、フロントエンドの依存関係ロックファイルを更新しました。新しい設定名を指定しない場合は従来の設定名も使えます。 [#119] [#121] [#122] [#127] [#133]

## Español

- Busca en el historial de aprobaciones, consulta quién tomó cada decisión y exporta los registros coincidentes en CSV o JSON. Los archivos pueden contener parámetros y resultados sensibles. El panel incluye una guía de configuración y la lista de tareas se adapta a pantallas estrechas. [#134] [#136]
- Las solicitudes con formato Anthropic pueden marcar el historial para que el proveedor lo almacene temporalmente en caché. Las pasarelas pueden ignorar la marca. La escritura puede aumentar el coste si la conversación termina antes de reutilizar la caché. No se midió el ahorro real. [#129]
- El límite de espera de las cabeceras y de cada lectura bloqueada es de 300 segundos por defecto. Usa `0` en `SCOPEWEAVER_LLM_HEADER_TIMEOUT_SECONDS` o `SCOPEWEAVER_LLM_IDLE_TIMEOUT_SECONDS` para desactivar ese límite. Se puede probar otro perfil antes de entregar el primer evento. Las llamadas principales al modelo usan el tiempo restante con un mínimo de un segundo. Se descartan las llamadas incompletas al interrumpirse la respuesta. [#130] [#131]
- Al restaurar un archivo se reservan los identificadores y se ajustan las secuencias de PostgreSQL afectadas. Las escrituras en esas tablas pueden quedar en espera. Si un identificador de alcance pertenece a otra tarea, se revierte la restauración. [#132]
- Se actualizaron el sitio multilingüe, los nombres de configuración, la gestión del proxy y el archivo de bloqueo de dependencias del frontend. Los nombres anteriores siguen funcionando si no se especifican los nuevos. [#119] [#121] [#122] [#127] [#133]

[#119]: https://github.com/cskwork/scopeweaver/pull/119
[#121]: https://github.com/cskwork/scopeweaver/pull/121
[#122]: https://github.com/cskwork/scopeweaver/pull/122
[#127]: https://github.com/cskwork/scopeweaver/pull/127
[#129]: https://github.com/cskwork/scopeweaver/pull/129
[#130]: https://github.com/cskwork/scopeweaver/pull/130
[#131]: https://github.com/cskwork/scopeweaver/pull/131
[#132]: https://github.com/cskwork/scopeweaver/pull/132
[#133]: https://github.com/cskwork/scopeweaver/pull/133
[#134]: https://github.com/cskwork/scopeweaver/pull/134
[#136]: https://github.com/cskwork/scopeweaver/pull/136
