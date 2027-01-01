package dataset

import "testing"

func TestReadNSEList(t *testing.T) {
	main, err := readNSEList([]byte("SYMBOL,NAME OF COMPANY, SERIES, DATE OF LISTING, PAID UP VALUE, MARKET LOT, ISIN NUMBER, FACE VALUE\n" +
		"RELIANCE,Reliance Industries Limited,EQ,29-NOV-1995,10,1,INE002A01018,10\nBAD,No ISIN,EQ,29-NOV-1995,10,1,,10\nODD,No date,BE,-,0,1,INE144J01027,0\n"))
	if err != nil || len(main) != 2 {
		t.Fatalf("%v, %d rows", err, len(main))
	}
	if r := main[0]; r.company != "Reliance Industries Limited" || r.listedOn != "1995-11-29" || *r.faceValue != 10 || *r.paidUp != 10 || *r.lot != 1 {
		t.Errorf("RELIANCE read as %+v", r)
	}
	if r := main[1]; r.listedOn != "" || r.faceValue != nil || r.paidUp != nil {
		t.Errorf("missing figures must stay missing: %+v", r)
	}
	sme, err := readNSEList([]byte("SYMBOL,NAME_OF_COMPANY,SERIES,DATE_OF_LISTING,PAID_UP_VALUE,ISIN_NUMBER,FACE_VALUE,\nECOFUEL,Eco Fuel Systems (India) Limited,ST,29-Dec-26,10,INE1CBG01019,10,\n"))
	if err != nil || len(sme) != 1 || sme[0].listedOn != "2026-12-29" || sme[0].lot != nil {
		t.Errorf("SME list: %v %+v", err, sme)
	}
	if _, err := readNSEList([]byte("<html>Access Denied</html>\nx\n")); err == nil {
		t.Error("an error page was taken for a list")
	}
}
