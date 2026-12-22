package stellar

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)



func ExampleDecodeEntryData() {
	var entry xdr.LedgerEntryData
	entry.Type = xdr.LedgerEntryTypeContractData
	var hash xdr.Hash
	entry.ContractData = &xdr.ContractDataEntry{
		Contract: xdr.MustScAddress("CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"),
		Key:      xdr.ScVal{Type: xdr.ScValTypeScvLedgerKeyContractInstance},
		Durability: xdr.ContractDataDurabilityPersistent,
		Val:      xdr.ScVal{Type: xdr.ScValTypeScvInstance, Instance: &xdr.ScContractInstance{Executable: xdr.ContractExecutable{Type: xdr.ContractExecutableTypeContractExecutableWasm, WasmHash: &hash}}},
	}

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
	// LedgerEntryTypeContractData
}
