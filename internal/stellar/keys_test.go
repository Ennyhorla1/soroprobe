package stellar

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)

func ExampleDecodeEntryData() {
	var entry xdr.LedgerEntryData
	entry.Type = xdr.LedgerEntryTypeAccount
	acc := xdr.AccountEntry{
		AccountId:     xdr.MustAddress("GDGU3VPXQHOWIJMGDRM2SUZZGIZ2A2VCD5H24L77B42DRQY3GZZXHV7H").ToAccountId(),
		Balance:       100,
		SeqNum:        1,
		Flags:         0,
		HomeDomain:    "",
		InflationDest: nil,
		Signers:       nil,
	}
	entry.Account = &acc

	base64Str, err := xdr.MarshalBase64(entry)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	decoded, err := DecodeEntryData(base64Str)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(decoded.Type)
	// Output:
	// LedgerEntryTypeAccount
}
