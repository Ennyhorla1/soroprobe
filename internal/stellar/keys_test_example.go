package stellar

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)

func ExampleDecodeEntryData() {
	var entry xdr.LedgerEntryData
	entry.Type = xdr.LedgerEntryTypeAccount
	account := xdr.AccountEntry{
		AccountId: xdr.MustAddress("GBE7S4LTY4MUGXW7NMLN2L3Z6HBYZ77IWD3I4K5XW2A3Y22TUV5VLZKI"),
	}
	entry.Account = &account

	base64Str, err := xdr.MarshalBase64(entry)
	if err != nil {
		fmt.Println(err)
		return
	}

	decoded, err := DecodeEntryData(base64Str)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(decoded.Account.AccountId.Address())
	// Output:
	// GBE7S4LTY4MUGXW7NMLN2L3Z6HBYZ77IWD3I4K5XW2A3Y22TUV5VLZKI
}
