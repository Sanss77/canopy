package crypto

import (
	plugincrypto "github.com/canopy-network/go-plugin/crypto"
	"google.golang.org/protobuf/types/known/anypb"
)

// GetSignBytes returns the canonical bytes for signing a transaction.
// Delegates to the shared plugin crypto implementation.
func GetSignBytes(msgType string, msg *anypb.Any, time, createdHeight, fee uint64, memo string, networkID, chainID uint64) ([]byte, error) {
	return plugincrypto.GetSignBytes(msgType, msg, time, createdHeight, fee, memo, networkID, chainID)
}
