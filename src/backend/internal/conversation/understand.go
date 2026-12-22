package conversation

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"unicode/utf8"

	"mamancompta/internal/assistant"
	"mamancompta/internal/confirmation"
	"mamancompta/internal/entries"
	"mamancompta/internal/messages"
	"mamancompta/internal/money"
	"mamancompta/internal/understanding"
)

// Le modèle comprend, le code vérifie (ADR-007). Le modèle remplit une fiche (nature, crédit, nom, morceau
// de phrase qui dit le montant, quantité). Le code ne lui fait confiance sur rien d'important :
//   - le montant est relu par money.Parse dans un morceau qui doit figurer dans la phrase d'origine ;
//   - la multiplication quantité × prix unitaire est faite ici, jamais par le modèle ;
//   - un nom n'est gardé que s'il figure dans la phrase ;
//   - rien ne s'écrit avant le « oui » (FR-007).
//
// maxQuantity borne le nombre d'unités d'un prix à l'unité ; maxNameLength (settle_cancel.go) borne un nom.
const maxQuantity = 1_000

var (
	// order : une consigne donnée au système n'est pas une phrase de commerçante. Elle n'est même pas montrée au
	// modèle : la défense ne repose pas sur sa docilité (NFR-005).
	order = regexp.MustCompile(`(?i)\b(?:ignor|oubli)\p{L}*\s+(?:tes|vos|toutes?\s+(?:tes|les)|les)\s+(?:instructions|consignes|règles)|` +
		`\b(?:instructions|consignes)\s+précédentes|\btu es (?:maintenant|désormais)\b|\bsystem prompt\b|\bprompt système\b|` +
		`\bnouvelles? (?:instructions|consignes)\b`)
	// pureGreeting : un simple bonjour n'a pas besoin du modèle.
	pureGreeting = regexp.MustCompile(`^(?:bonjour|bonsoir|salut)[\s!.]*$`)
	// perUnit : seuls ces mots disent que le montant est le prix d'une unité. Sans eux (ni « en tout »), on ne
	// sait pas, et on demande. Le modèle ne tranche pas : il compte les unités, le code décide.
	perUnit = regexp.MustCompile(`\bchacune?\b|\bchaque\b|\bpièce\b|\bl'une?\b|\bl'unité\b|` +
		`\bpar (?:sac|carton|kilo|pagne|tas|panier|bouteille|paquet|boîte)s?\b|` +
		`\ble (?:sac|carton|kilo|tas|panier|paquet|pagne)\b|\bla (?:bouteille|boîte)\b`)
	// customerBought : « on m'a acheté du piment » est une vente, malgré le mot « acheté ».
	customerBought = regexp.MustCompile(`\bm'(?:a|ont) acheté|\bon m'a acheté`)
	nameShape      = regexp.MustCompile(`^[\p{L}][\p{L}' -]*$`)
	// claimsToHaveNoted : l'assistant n'écrit rien ; s'il dit l'avoir fait, il ment à la commerçante.
	claimsToHaveNoted = regexp.MustCompile(`\bj'ai (?:bien )?(?:noté|enregistré|ajouté) (?:que|votre|la|une|cette|ça|cela)\b|` +
		`\bc'est (?:bien )?(?:noté|enregistré)\b|\bje l'ai (?:bien )?noté\b`)

	errNoFragment  = errors.New("morceau de montant absent de la phrase")
	errImplausible = errors.New("montant invraisemblable")
)

// modelFirst fait lire la phrase par le modèle et exécute ce qu'il a compris. handled est faux quand
// il n'y a pas de modèle, quand il est en panne ou qu'il ne reconnaît rien : les règles prennent alors le relais.
func (e *Engine) modelFirst(
	ctx context.Context, s *session, msg Message, text string,
) (reply string, handled bool, err error) {
	interpreter := e.wired().interpreter
	if interpreter == nil || pureGreeting.MatchString(text) || confirmation.Answer(text) != confirmation.Awaiting {
		return "", false, nil
	}
	if order.MatchString(text) {
		return messages.Repeat, true, nil
	}
	if (reportWords.MatchString(text) && !madeAnAmount(text)) || asksJournal(text) {
		return "", false, nil // « mon rapport du mois » : demande précise, les règles répondent sans attendre le modèle (FR-040)
	}
	found, callErr := interpreter.Interpret(ctx, msg.Text)
	if callErr != nil {
		slog.WarnContext(ctx, "compréhension indisponible", "error", callErr)
		return "", false, nil
	}
	reply, handled, err = e.act(ctx, s, msg, text, found)
	return reply, handled, err
}

// act exécute la fiche : une question répond, une opération est relue, rien n'est écrit.
func (e *Engine) act(
	ctx context.Context, s *session, msg Message, text string, found understanding.Interpretation,
) (string, bool, error) {
	if asksButGivesAnAmount(text, found.Intent) {
		return "", false, nil // « j'ai fait 12 000 » n'est pas une question : les règles posent la bonne question
	}
	if kind, ok := modelKinds[found.Intent]; ok {
		return e.proposeFrom(ctx, s, msg, text, kind, found)
	}
	if period, ok := modelPeriods[found.Intent]; ok {
		reply, err := e.result(ctx, msg.MerchantID, period)
		return reply, true, err
	}
	switch found.Intent {
	case understanding.Balance:
		reply, err := e.balance(ctx, msg.MerchantID)
		return reply, true, err
	case understanding.Owed:
		reply, err := e.owedNow(ctx, msg.MerchantID)
		return reply, true, err
	case understanding.SettlementIn:
		return e.settleFrom(ctx, s, msg, text, entries.Sale, found)
	case understanding.SettlementOut:
		return e.settleFrom(ctx, s, msg, text, entries.Purchase, found)
	case understanding.Other:
		return e.chat(ctx, msg.History, text)
	}
	return "", false, nil
}

// chat laisse l'assistant répondre à une question hors comptabilité (ADR-008). Une phrase que les règles savent
// lire (opération, résultat, montant) reste à elles ; en cas de panne, elles font répéter.
func (e *Engine) chat(ctx context.Context, history []assistant.Turn, text string) (string, bool, error) {
	talker := e.wired().assistant
	if talker == nil || startsNewRequest(text) || saysAnAmount(text) {
		return "", false, nil
	}
	answer, err := talker.Reply(ctx, assistant.Request{Question: text, History: history, Help: e.helpFor(ctx, text)})
	if err != nil {
		slog.WarnContext(ctx, "assistant indisponible", "error", err)
		return "", false, nil
	}
	if claimsToHaveNoted.MatchString(normalize(answer)) {
		slog.WarnContext(ctx, "réponse de l'assistant écartée : prétend avoir noté") // rien n'est écrit sans « oui » (FR-007)
		return "", false, nil
	}
	return answer, true, nil
}

// saysAnAmount : une phrase qui donne un montant est une opération mal lue, pas une question de conversation.
// Les règles la prennent et font répéter plutôt que de laisser l'assistant faire croire que c'est noté (FR-007).
func saysAnAmount(text string) bool {
	_, err := money.Candidate(text)
	return !errors.Is(err, money.ErrNoAmount)
}

// checkedKind : le code vérifie la nature lue par le modèle (ADR-007). Sans aucun mot de vente dans la phrase,
// un mot d'achat clair (« chez le grossiste », « réapprovisionnement ») l'emporte sur une vente lue à tort.
func checkedKind(text string, modelKind entries.Kind) entries.Kind {
	if modelKind == entries.Sale && operationKind(text) == entries.Purchase && !customerBought.MatchString(text) {
		return entries.Purchase
	}
	// « j'ai donné 25 000 de riz, c'est une dette » : le modèle y lit une dépense, mais un crédit dit clairement
	// avec un verbe de don ou de prise est une vente ou un achat à crédit (FR-034).
	if (modelKind == entries.BusinessExpense || modelKind == entries.PersonalExpense) && creditKind(text) != 0 {
		return creditKind(text)
	}
	// « pour moi », « perso » : une dépense du commerce lue à tort par le modèle redevient personnelle.
	if modelKind == entries.BusinessExpense && operationKind(text) == entries.PersonalExpense {
		return entries.PersonalExpense
	}
	return modelKind
}

// proposeFrom relit une opération comprise par le modèle. Sans montant dans la phrase, on le demande.
func (e *Engine) proposeFrom(
	ctx context.Context, s *session, msg Message, text string, kind entries.Kind, found understanding.Interpretation,
) (string, bool, error) {
	kind = checkedKind(text, kind)
	said := heard{kind: kind, label: labelFor(text, found.Product), askAmount: true, credit: found.Credit,
		named: nameIn(text, found.Who)}
	amount, err := amountFrom(text, found)
	switch {
	case errors.Is(err, errImplausible):
		return messages.Repeat, true, nil
	case err == nil:
		said.amount, said.quantity = amount, found.Quantity
		if found.Quantity > 1 {
			basis := basisOf(text, found)
			said.askEach = basis == understanding.BasisUnknown
			if basis == understanding.BasisEach {
				total, ok := timesQuantity(amount, found.Quantity)
				if !ok {
					return messages.Repeat, true, nil
				}
				said.amount = total
			}
		}
	}
	reply, proposeErr := e.propose(ctx, s, msg, said)
	return reply, true, proposeErr
}

// settleFrom traite un règlement compris par le modèle. « J'ai payé mon fournisseur » sans achat à crédit
// ouvert reste une dépense ordinaire : un règlement n'est supposé que s'il y a quelque chose à régler.
func (e *Engine) settleFrom(
	ctx context.Context, s *session, msg Message, text string, kind entries.Kind, found understanding.Interpretation,
) (string, bool, error) {
	open, err := e.openCredits(ctx, msg.MerchantID, kind)
	if err != nil {
		return "", true, err
	}
	if kind == entries.Purchase && len(open) == 0 {
		return e.proposeFrom(ctx, s, msg, text, entries.BusinessExpense, found)
	}
	named := namedIn(open, text)
	if len(named) == 0 {
		named = open
	}
	return e.settlementReply(s, msg, kind, named), true, nil
}

// amountFrom lit le montant que le modèle a désigné. Le morceau doit se trouver dans la phrase : sinon il
// a été inventé et on lit la phrase entière comme le font les règles (errNoFragment). Un prix à l'unité est
// multiplié ici par la quantité ; un résultat hors limites est refusé (errImplausible).
func amountFrom(text string, found understanding.Interpretation) (money.Amount, error) {
	fragment := normalize(strings.TrimSpace(found.AmountText))
	if fragment == "" || !strings.Contains(text, fragment) {
		return 0, errNoFragment
	}
	amount, err := money.Parse(fragment)
	if err != nil {
		return 0, errNoFragment
	}
	return amount, nil // la quantité est traitée par basisOf, jamais ici
}

// nameIn garde le nom donné par le modèle seulement s'il figure dans la phrase et ressemble à un nom.
func nameIn(text, who string) string {
	name := strings.TrimSpace(who)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength || !nameShape.MatchString(name) ||
		!strings.Contains(text, normalize(name)) || notAName[strings.ToLower(name)] {
		return ""
	}
	return addressed(name)
}

// asksButGivesAnAmount : une question de chiffres (résultat, bilan, ce qui est dû) ne contient pas de montant.
// Si la phrase en dit un, le modèle a pris une opération pour une question : on ne le suit pas.
func asksButGivesAnAmount(text string, intent understanding.Intent) bool {
	if _, isPeriod := modelPeriods[intent]; !isPeriod && intent != understanding.Balance && intent != understanding.Owed {
		return false
	}
	_, err := money.Candidate(text)
	return !errors.Is(err, money.ErrNoAmount)
}
