package core

import (
	"testing"

	"github.com/stretchr/testify/require"

	txindexmocks "github.com/cometbft/cometbft/state/txindex/mocks"
)

func TestTxSearchDisabled(t *testing.T) {
	txIndexer := txindexmocks.NewTxIndexer(t)
	env := &Environment{TxIndexer: txIndexer}

	result, err := env.TxSearch(nil, "tx.height > 0", true, nil, nil, "desc")

	require.Nil(t, result)
	require.ErrorIs(t, err, errTxSearchDisabled)
	require.EqualError(t, err, "tx_search is disabled")
	txIndexer.AssertNotCalled(t, "Search")
}
