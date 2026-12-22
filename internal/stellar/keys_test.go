package stellar

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)



func ExampleDecodeEntryData() {
	var entry xdr.LedgerEntryData
	entry.Type = xdr.LedgerEntryTypeAccount
	entry.Account = &xdr.AccountEntry{
		AccountId: xdr.MustAddress("GBRPYHILSTCZ3BZJCPV7FVYU3TONTVNR3QA7IMEMVECIA5V7WUYETK7Z"),
		Balance:   10000000,
	}

	base64Str, err := xdr.MarshalBase64(entry)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	account, err := DecodeEntryData(base64Str)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(account.Account.Balance)
	// Output:
	// 10000000
}
