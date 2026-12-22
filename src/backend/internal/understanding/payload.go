package understanding

// payload construit la requête : réponse contrainte par un schéma JSON et
// température nulle, pour des réponses aussi stables que possible.
func (o *OpenAICompatible) payload(text string) map[string]any {
	body := map[string]any{
		"model":       o.settings.Model,
		"temperature": 0,
		"messages": []map[string]string{
			{"role": "system", "content": prompt},
			{"role": "user", "content": text},
		},
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "interpretation", "strict": true, "schema": schema()},
		},
	}
	if o.settings.ReasoningEffort != "" {
		body["reasoning_effort"] = o.settings.ReasoningEffort
	}
	return body
}

func schema() map[string]any {
	intents := []Intent{Sale, Purchase, BusinessExpense, PersonalExpense, SettlementIn, SettlementOut,
		ResultDay, ResultWeek, ResultMonth, Balance, Owed, Other}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"intent", "product", "credit", "who", "amount_text", "quantity", "price_basis"},
		"properties": map[string]any{
			"intent":      map[string]any{"type": "string", "enum": intents},
			"product":     map[string]any{"type": "string"},
			"credit":      map[string]any{"type": "boolean"},
			"who":         map[string]any{"type": "string"},
			"amount_text": map[string]any{"type": "string"},
			"quantity":    map[string]any{"type": "integer", "minimum": 0, "maximum": 1000},
			"price_basis": map[string]any{"type": "string", "enum": []PriceBasis{BasisTotal, BasisEach, BasisUnknown}},
		},
	}
}
