package fusion

import (
	"math"
	"testing"

	"github.com/1inch/1inch-sdk-go/v5/common/fusionorder"
	"github.com/stretchr/testify/require"
)

func TestFusionAuctionPointCount(t *testing.T) {
	preset := &Preset{
		AuctionDuration: 60,
		Points:          make([]AuctionPointClass, math.MaxUint8),
		GasCost:         GasCostConfigClass{GasPriceEstimate: "0"},
	}
	details, err := CreateAuctionDetails(preset, 0)
	require.NoError(t, err)
	require.Len(t, details.Points, math.MaxUint8)

	params := &BuildAmountGetterDataParams{
		AuctionDetails:      details,
		PostInteractionData: &SettlementPostInteractionData{},
	}
	encoded, err := BuildAmountGetterData(params, true)
	require.NoError(t, err)
	require.NotEmpty(t, encoded)

	preset.Points = append(preset.Points, AuctionPointClass{})
	invalidDetails, err := CreateAuctionDetails(preset, 0)
	require.ErrorContains(t, err, "at most 255 points")
	require.Nil(t, invalidDetails)

	// Callers can also supply or modify AuctionDetails directly.
	params.AuctionDetails.Points = append(details.Points, fusionorder.AuctionPoint{})
	encoded, err = BuildAmountGetterData(params, true)
	require.ErrorContains(t, err, "at most 255 points")
	require.Empty(t, encoded)
}
