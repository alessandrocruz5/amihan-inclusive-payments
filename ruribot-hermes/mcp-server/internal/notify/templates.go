// Package notify holds the Telegram Bot API sender and every fixed borrower- and
// teller-facing text (plan S7, D10, D12).
//
// NOTE: the Tagalog (tl) strings are drafts pending a native speaker's check.
package notify

import (
	"strconv"
	"strings"

	"ruribot/internal/rules"
)

const (
	privacyEN = "Ruri is a TEST PILOT of a rural bank's loan application assistant. Please do not send real documents. If you continue, the bank will store the photos you send, what is read from them, and this chat's case record, only to prepare your loan file. They are normally deleted about 30 days after your case's last activity. A bank teller makes every decision. You can withdraw your application at any time. Do you agree?"
	privacyTL = "Si Ruri ay TEST PILOT ng loan application assistant ng isang rural bank. Huwag magpadala ng totoong dokumento. Kung magpapatuloy ka, itatago ng bangko ang mga larawang ipapadala mo, ang mga nabasa mula rito, at ang record ng kasong ito, para lamang ihanda ang iyong loan file. Karaniwang binubura ang mga ito mga 30 araw matapos ang huling aktibidad sa iyong kaso. Isang teller ng bangko ang magpapasya. Maaari mong bawiin ang iyong aplikasyon anumang oras. Pumapayag ka ba?"

	maxNoteRunes      = 300
	maxApplicantRunes = 80
)

// PrivacyNotice returns the server-owned privacy notice for a version. Only "v1" exists.
func PrivacyNotice(version string) (en, tl string, ok bool) {
	if version == "v1" {
		return privacyEN, privacyTL, true
	}
	return "", "", false
}

func isTL(lang string) bool { return lang == "tl" }

// BorrowerApproved is the message sent to the borrower on approval.
func BorrowerApproved(lang, caseNo string) string {
	if isTL(lang) {
		return "Magandang balita: inaprubahan ng bangko ang iyong loan application " + caseNo + ". Kokontakin ka ng bangko tungkol sa susunod na hakbang. — Ruri (test pilot)"
	}
	return "Good news: the bank approved your loan application " + caseNo + ". The bank will contact you about the next steps. — Ruri (test pilot)"
}

// BorrowerDeclined is the message sent to the borrower on a decline.
func BorrowerDeclined(lang, caseNo string) string {
	if isTL(lang) {
		return "Hindi naaprubahan ang iyong loan application " + caseNo + " sa ngayon. Maaari mong itanong sa bangko ang dahilan. — Ruri (test pilot)"
	}
	return "Your loan application " + caseNo + " was not approved this time. You can ask the bank for the reason. — Ruri (test pilot)"
}

// BorrowerMoreInfo asks the borrower for more. labels are already in the borrower's
// language (the caller passes label or label_tl per lang). The note is flattened
// with rules.OneLine and capped at 300 runes; the note line is left out when empty.
func BorrowerMoreInfo(lang, caseNo string, labels []string, note string) string {
	note = capRunes(rules.OneLine(note), maxNoteRunes)
	var b strings.Builder
	if isTL(lang) {
		b.WriteString("Kailangan pa ng bangko para sa iyong loan application " + caseNo + ":\n")
	} else {
		b.WriteString("The bank needs more for your loan application " + caseNo + ":\n")
	}
	for _, l := range labels {
		b.WriteString("- " + l + "\n")
	}
	if note != "" {
		if isTL(lang) {
			b.WriteString("Paalala mula sa bangko: " + note + "\n")
		} else {
			b.WriteString("Note from the bank: " + note + "\n")
		}
	}
	if isTL(lang) {
		b.WriteString("Ipadala ang mga larawan dito at sabihan si Ruri kapag tapos na.")
	} else {
		b.WriteString("Send the photos here and tell Ruri when you're done.")
	}
	return b.String()
}

// TellerReady is the teller DM sent when a case is submitted for review.
func TellerReady(caseNo, applicant, product string, present, total, flags int) string {
	applicant = capRunes(rules.OneLine(applicant), maxApplicantRunes)
	return "New loan file ready: " + caseNo + " · " + applicant + " · " + product + " · " +
		strconv.Itoa(present) + "/" + strconv.Itoa(total) + " present · " + strconv.Itoa(flags) + " flag(s)"
}

func capRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
