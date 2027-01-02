// SPDX-License-Identifier: EUPL-1.2

package forge

import "testing"

// TestMessageTemporaire : msg_lance pose un message pour n tours ; msg_trame l'affiche chaque tour,
// décrémente le compte, puis l'efface quand il se termine (vu_msg repasse à 0).
func TestMessageTemporaire(t *testing.T) {
	t.Parallel()
	src := "        INCLUDE \"depart.inc\"\n" +
		"debut   JSR prepare\n" +
		"        LDA #BLANC\n        STA msg_teinte\n        LDA #NOIR\n        STA msg_fond\n" +
		"        LDA #60\n        STA msg_x\n        LDA #120\n        STA msg_y\n" +
		"        LDX #texte\n        LDA #3\n        JSR msg_lance\n" +
		"        LDA msgt\n        STA $C700\n" + // durée juste posée
		"        JSR msg_trame\n        LDA msgt\n        STA $C701\n        LDX vu_msg\n        STX $C703\n" + // un tour : msgt 3->2, vu_msg = texte
		"        JSR msg_trame\n        JSR msg_trame\n        LDA msgt\n        STA $C702\n" + // trois tours : msgt = 0
		"        JSR msg_trame\n        LDX vu_msg\n        STX $C705\n" + // tour de trop : efface, vu_msg = 0
		"spin    BRA spin\n" +
		"texte   FCC \"HI\"\n        FCB 0\n" +
		"        INCLUDE \"outils.inc\"\n"
	p := avecSource(t, "asm", src)
	r := cartoucheT(t, p, "120", "m:C700", "m:C701", "m:C702", "m:C703", "m:C704", "m:C705", "m:C706")
	if r[0] != 3 {
		t.Errorf("après msg_lance, msgt = %d, voulu 3", r[0])
	}
	if r[1] != 2 {
		t.Errorf("après un tour, msgt = %d, voulu 2", r[1])
	}
	if r[2] != 0 {
		t.Errorf("après trois tours, msgt = %d, voulu 0", r[2])
	}
	if r[3] == 0 && r[4] == 0 {
		t.Error("après un tour, vu_msg devrait pointer le texte affiché")
	}
	if r[5] != 0 || r[6] != 0 {
		t.Errorf("après la fin, vu_msg devrait repasser à 0 (effacé), vu %d %d", r[5], r[6])
	}
}
