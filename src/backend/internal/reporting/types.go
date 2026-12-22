// Package reporting calcule le résultat d'une période (FR-011).
package reporting

import (
	"mamancompta/internal/entries"
	"mamancompta/internal/money"
)

// Period est la période demandée.
type Period int

// Périodes de FR-011 ; la semaine commence le lundi.
const (
	Day Period = iota + 1
	Week
	Month
)

// Books réunit ce qu'il faut pour calculer : les écritures et les règlements **en vigueur**
// (ni annulés ni remplacés) d'une commerçante.
type Books struct {
	Entries     []entries.Entry
	Settlements []entries.Settlement
}

// Summary est le résultat d'une période. Net = ventes - achats - dépenses professionnelles,
// compté à l'encaissement ou au paiement (FR-034, D1). Les estimations sont comptées (D3).
type Summary struct {
	Period  Period
	Net     money.Amount
	HasData bool // faux : ne communiquer aucun montant (NFR-015)
	// ToCollect et ToPay sont ce qui reste à encaisser et à payer, toutes dates confondues :
	// c'est un stock, pas un flux de la période.
	ToCollect money.Amount
	ToPay     money.Amount
}
