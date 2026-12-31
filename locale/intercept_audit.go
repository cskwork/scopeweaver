package locale

// Approval history: export column labels and filter errors.
func init() {
	RegisterAll(map[string]map[Lang]string{
		"audit.requested_at":                     {En: "Requested at", Ko: "요청 시간", ZhHans: "请求时间", ZhHant: "請求時間", Ja: "要求日時", Es: "Solicitado el"},
		"audit.decided_at":                       {En: "Decided at", Ko: "결정 시간", ZhHans: "决定时间", ZhHant: "決定時間", Ja: "判定日時", Es: "Decidido el"},
		"audit.status":                           {En: "Status", Ko: "상태", ZhHans: "状态", ZhHant: "狀態", Ja: "状態", Es: "Estado"},
		"audit.source":                           {En: "Decision source", Ko: "결정 출처", ZhHans: "决定来源", ZhHant: "決定來源", Ja: "判定元", Es: "Origen de la decisión"},
		"audit.tool":                             {En: "Tool", Ko: "도구", ZhHans: "工具", ZhHant: "工具", Ja: "ツール", Es: "Herramienta"},
		"audit.parameters":                       {En: "Parameters", Ko: "매개변수", ZhHans: "参数", ZhHant: "參數", Ja: "パラメータ", Es: "Parámetros"},
		"audit.rule":                             {En: "Matched rule", Ko: "일치한 규칙", ZhHans: "匹配规则", ZhHant: "符合的規則", Ja: "一致したルール", Es: "Regla coincidente"},
		"audit.reason":                           {En: "Reason", Ko: "사유", ZhHans: "原因", ZhHant: "原因", Ja: "理由", Es: "Motivo"},
		"audit.task":                             {En: "Task", Ko: "작업", ZhHans: "任务", ZhHant: "任務", Ja: "タスク", Es: "Tarea"},
		"audit.conversation":                     {En: "Conversation", Ko: "대화", ZhHans: "对话", ZhHant: "對話", Ja: "会話", Es: "Conversación"},
		"audit.agent":                            {En: "Agent", Ko: "에이전트", ZhHans: "代理", ZhHant: "代理", Ja: "エージェント", Es: "Agente"},
		"audit.decided_by":                       {En: "Decided by", Ko: "결정한 주체", ZhHans: "决定者", ZhHant: "決定者", Ja: "決定者", Es: "Decidido por"},
		"audit.execution":                        {En: "Execution status", Ko: "실행 상태", ZhHans: "执行状态", ZhHant: "執行狀態", Ja: "実行状態", Es: "Estado de ejecución"},
		"Could not export the approval summary.": {En: "Could not export the approval summary.", Ko: "승인 요약을 내보낼 수 없습니다.", ZhHans: "无法导出审批摘要。", ZhHant: "無法匯出核准摘要。", Ja: "承認の概要を出力できませんでした。", Es: "No se pudo exportar el resumen de aprobaciones."},

		"view must be summary or full":                                   {En: "Choose summary or full for the export view.", Ko: "내보내기 범위로 summary 또는 full을 선택하세요.", ZhHans: "导出视图请选择 summary 或 full。", ZhHant: "匯出檢視請選擇 summary 或 full。", Ja: "エクスポートする項目に summary または full を指定してください。", Es: "Elige summary o full como vista de exportación."},
		"format must be csv or json":                                     {En: "format must be csv or json", Ko: "format은 csv 또는 json이어야 합니다", ZhHans: "format 必须是 csv 或 json", ZhHant: "format 必須是 csv 或 json", Ja: "format は csv または json である必要があります", Es: "format debe ser csv o json"},
		"q must be valid text of at most %d characters":                  {En: "q must be valid text of at most %d characters", Ko: "q는 최대 %d자의 올바른 텍스트여야 합니다", ZhHans: "q 必须是最多 %d 个字符的有效文本", ZhHant: "q 必須是最多 %d 個字元的有效文字", Ja: "q は %d 文字以内の有効なテキストである必要があります", Es: "q debe ser un texto válido de %d caracteres como máximo"},
		"%s must be an RFC 3339 timestamp, such as 2026-01-31T00:00:00Z": {En: "%s must be an RFC 3339 timestamp, such as 2026-01-31T00:00:00Z", Ko: "%s은(는) 2026-01-31T00:00:00Z와 같은 RFC 3339 시각이어야 합니다", ZhHans: "%s 必须是 RFC 3339 时间，例如 2026-01-31T00:00:00Z", ZhHant: "%s 必須是 RFC 3339 時間，例如 2026-01-31T00:00:00Z", Ja: "%s は 2026-01-31T00:00:00Z のような RFC 3339 形式の日時である必要があります", Es: "%s debe ser una fecha y hora RFC 3339, por ejemplo 2026-01-31T00:00:00Z"},
	})
}
