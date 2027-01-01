# ScopeWeaver v0.11.0 — Approval summaries, restore previews and request diagnostics

[English](#english) · [한국어](#한국어) · [简体中文](#简体中文) · [繁體中文](#繁體中文) · [日本語](#日本語) · [Español](#español)

## English

- Export approval summaries as CSV or JSON. The summary includes IDs, dates, statuses and decision sources. Detailed exports require confirmation in the UI and may contain private information. Existing API clients still receive full details unless they request `view=summary`.
- Download task status and recorded coverage together. A completed task can have partial coverage. Unknown totals and unrecorded stop reasons are labeled. This change affects reporting only.
- Preview archive counts, occupied numeric IDs and tables where writes may wait. A preview reserves nothing. Restore checks again. Back up PostgreSQL and the data directory together before updating. Keep configuration and keys protected separately. Binary rollback restores the program only.
- Compare cache reads and writes within input usage. Prices remain unknown. Review recent request timeouts, cancellations and backup attempts under LLM rotation settings. [Provider setup and cache guidance](../docs/llm-providers.md#custom-base-url) now covers compatible endpoints and key selection.
- The account menu stays accessible on narrow screens. CI checks the full chat inventory in two groups and launches each packaged executable on its native platform before publication. [#142]

## 한국어

- 승인 요약을 CSV 또는 JSON으로 내보낼 수 있습니다. 요약에는 ID, 날짜, 상태와 결정 출처가 포함됩니다. 민감한 정보가 포함될 수 있는 상세 내보내기는 화면에서 확인을 거칩니다. 기존 API는 `view=summary`를 지정하지 않으면 상세 정보를 반환합니다.
- 작업 상태와 기록된 검토 범위를 함께 내려받을 수 있습니다. 완료된 작업도 검토 범위가 일부일 수 있습니다. 전체 개수나 중단 이유가 기록되지 않은 경우 이를 표시합니다. 작업 실행 방식은 그대로입니다.
- 복원하기 전에 기록 수, 사용 중인 숫자 ID와 쓰기가 지연될 수 있는 테이블을 확인할 수 있습니다. 미리 보기는 ID를 예약하지 않으며 복원할 때 다시 검사합니다. 업데이트 전에 PostgreSQL과 데이터 디렉터리를 함께 백업하고 설정과 키는 별도로 보호하세요. 롤백은 프로그램만 되돌립니다.
- 입력 사용량에서 캐시 읽기와 쓰기를 비교할 수 있습니다. 요금은 알 수 없습니다. LLM 순환 설정에서 최근 시간 초과, 요청 취소, 예비 프로필 시도를 확인하세요. [공급자 안내](../docs/ko/llm-providers.md#custom-base-url)에 호환 서버의 주소 및 키 설정과 캐시 설명을 보완했습니다.
- 좁은 화면에서도 계정 메뉴를 사용할 수 있습니다. CI는 전체 채팅 테스트를 두 그룹으로 나눠 실행하고 배포 전에 각 플랫폼에서 패키지의 실행 파일을 확인합니다. [#142]

## 简体中文

- 审批摘要可导出为 CSV 或 JSON，包含 ID、日期、状态和决定来源。详细导出可能包含敏感信息，界面会要求确认。现有 API 客户端未指定 `view=summary` 时仍会收到详情。
- 可一并下载任务状态与已记录的覆盖情况。已完成的任务也可能仅覆盖一部分。总数或停止原因未记录时会明确说明。此项更改仅影响报告。
- 还原前可预览记录数、已占用的数字 ID 和写入可能需要等待的表。预览不会预留 ID，还原时会再次检查。更新前请同时备份 PostgreSQL 和数据目录，单独保护配置和密钥。回滚仅还原程序。
- 可在输入用量中比较缓存读写，费用仍为未知。LLM 轮换设置会显示近期超时、取消及备用配置尝试。[提供商指南](../docs/zh-Hans/llm-providers.md#custom-base-url)补充了兼容端点、密钥选择与缓存说明。
- 窄屏上也可访问账户菜单。CI 将完整聊天测试分为两组，并在发布前于各原生平台运行打包的可执行文件。 [#142]

## 繁體中文

- 核准摘要可匯出為 CSV 或 JSON，包含 ID、日期、狀態與決定來源。匯出詳細資料可能包含敏感資訊，介面會要求確認。既有 API 用戶端未指定 `view=summary` 時仍會收到詳細資料。
- 可一併下載任務狀態與已記錄的涵蓋情況。已完成的任務也可能僅涵蓋一部分。總數或停止原因未記錄時會明確說明。此項變更僅影響報告。
- 還原前可預覽紀錄數、已使用的數字 ID 和寫入可能需要等候的資料表。預覽不會保留 ID，還原時會再次檢查。更新前請同時備份 PostgreSQL 和資料目錄，另行保護設定與金鑰。回復舊版只會還原程式。
- 可在輸入用量中比較快取讀寫，費用仍為未知。LLM 輪替設定會顯示近期逾時、取消及備用設定的嘗試。[供應商指南](../docs/zh-Hant/llm-providers.md#custom-base-url)補充了相容端點、金鑰選擇與快取說明。
- 窄螢幕上也可使用帳號選單。CI 將完整聊天測試分為兩組，並在發布前於各原生平台執行封裝的執行檔。 [#142]

## 日本語

- 承認記録の概要を CSV または JSON で出力できます。ID、日時、状態、判定元が含まれます。機密情報を含み得る詳細出力では画面で確認を求めます。既存の API は `view=summary` を指定しない限り詳細を返します。
- タスクの状態と記録上の網羅状況をまとめて保存できます。完了でも対象が一部に限られる場合があります。総数や停止理由の記録がない場合は明示します。変更は表示と出力に限られます。
- 復元前に件数、使用中の数値 ID、書き込みが待機する可能性のあるテーブルを確認できます。プレビューでは ID を予約せず、復元時に再確認します。更新前に PostgreSQL とデータディレクトリを一緒にバックアップし、設定と鍵は別途保護してください。ロールバックで戻るのはプログラムだけです。
- 入力のうちキャッシュの読み書きに使われた量を比較できます。料金は不明です。LLM のローテーション設定には直近のタイムアウト、キャンセル、予備の試行を表示します。[プロバイダーガイド](../docs/ja/llm-providers.md#custom-base-url)に互換エンドポイント、鍵の選択、キャッシュの説明を追加しました。
- 狭い画面でもアカウントメニューを操作できます。CI は全チャットテストを 2 グループに分け、公開前に各プラットフォームでパッケージ内の実行ファイルを起動します。 [#142]

## Español

- Exporta resúmenes de aprobaciones en CSV o JSON con identificadores, fechas, estados y origen de las decisiones. La interfaz pide confirmación para descargar detalles que pueden incluir datos confidenciales. La API mantiene el detalle por defecto salvo que se solicite `view=summary`.
- Descarga el estado de la tarea junto con la cobertura registrada. Una tarea finalizada puede tener cobertura parcial. Se indican los totales y motivos de finalización desconocidos. El cambio se limita a los informes.
- Antes de restaurar, revisa los recuentos, los ID numéricos ocupados y las tablas cuyas escrituras podrían esperar. La vista previa no reserva ID. La restauración vuelve a comprobarlos. Antes de actualizar, guarda copias simultáneas de PostgreSQL y del directorio de datos. Protege la configuración y las claves por separado. La reversión solo recupera el programa.
- Compara lecturas y escrituras de caché dentro de la entrada. El coste sigue siendo desconocido. La configuración de rotación de LLM muestra tiempos de espera agotados, cancelaciones e intentos con otro perfil. La [guía de proveedores](../docs/es/llm-providers.md#custom-base-url) aclara los servidores compatibles, la selección de claves y la caché.
- El menú de cuenta sigue accesible en pantallas estrechas. CI ejecuta todos los casos de chat en dos grupos e inicia cada programa empaquetado en su plataforma antes de publicar. [#142]

[#142]: https://github.com/cskwork/scopeweaver/pull/142
