package fusionorder

import (
	"math"
	"testing"

	"github.com/1inch/1inch-sdk-go/v5/constants"
	"github.com/stretchr/testify/require"
)

func TestAuctionDetailsFromParamsRejectsInvalidFields(t *testing.T) {
	originalCalcStartTime := CalcAuctionStartTimeFunc
	CalcAuctionStartTimeFunc = func(startDelay, wait uint32) uint32 {
		return 1_700_000_000 + startDelay + wait
	}
	t.Cleanup(func() { CalcAuctionStartTimeFunc = originalCalcStartTime })

	tests := []struct {
		name string
		set  func(*CreateAuctionDetailsParams)
	}{
		{"duration above uint24", func(p *CreateAuctionDetailsParams) { p.AuctionDuration = constants.Uint24Max + 1 }},
		{"rate bump above uint24", func(p *CreateAuctionDetailsParams) { p.InitialRateBump = constants.Uint24Max + 1 }},
		{"gas bump above uint24", func(p *CreateAuctionDetailsParams) { p.GasCost.GasBumpEstimate = constants.Uint24Max + 1 }},
		{"coefficient above uint24", func(p *CreateAuctionDetailsParams) { p.Points[0].Coefficient = constants.Uint24Max + 1 }},
		{"delay above uint16", func(p *CreateAuctionDetailsParams) { p.Points[0].Delay = math.MaxUint16 + 1 }},
		{"start delay above uint32", func(p *CreateAuctionDetailsParams) { p.StartAuctionIn = 1 << 32 }},
		{"combined delays above uint32", func(p *CreateAuctionDetailsParams) { p.StartAuctionIn, p.AdditionalWaitPeriod = 1<<31, 1<<31 }},
		{"start time above uint32", func(p *CreateAuctionDetailsParams) { p.StartAuctionIn = 1 << 31; p.AdditionalWaitPeriod = 1 << 30 }},
		{"negative wait period", func(p *CreateAuctionDetailsParams) { p.AdditionalWaitPeriod = -1 }},
		{"fractional delay", func(p *CreateAuctionDetailsParams) { p.Points[0].Delay = 1.5 }},
		{"NaN duration", func(p *CreateAuctionDetailsParams) { p.AuctionDuration = float32(math.NaN()) }},
		{"infinite gas bump", func(p *CreateAuctionDetailsParams) { p.GasCost.GasBumpEstimate = float32(math.Inf(1)) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			params := CreateAuctionDetailsParams{
				AuctionDuration: 60,
				Points:          []AuctionPointInput{{Coefficient: 300, Delay: 15}},
				GasCost:         GasCostInput{GasPriceEstimate: "1000000000"},
			}
			test.set(&params)
			details, err := CreateAuctionDetailsFromParams(params)
			require.Error(t, err)
			require.Nil(t, details)
		})
	}
}

func TestAuctionDetailsConstructorsAgreeOnBounds(t *testing.T) {
	point := AuctionPoint{Coefficient: constants.Uint24Max, Delay: math.MaxUint16}
	gas := GasCostConfig{GasBumpEstimate: constants.Uint24Max, GasPriceEstimate: constants.Uint32Max}
	preset := PresetData{
		AuctionDuration: constants.Uint24Max,
		InitialRateBump: constants.Uint24Max,
		Points:          []AuctionPoint{point},
		GasCost:         gas,
	}

	actual, err := CreateAuctionDetailsFromPreset(&preset, 0)
	require.NoError(t, err)
	expected, err := NewAuctionDetails(actual.StartTime, constants.Uint24Max, constants.Uint24Max, []AuctionPoint{point}, gas)
	require.NoError(t, err)
	require.Equal(t, expected, actual)

	fromParams, err := CreateAuctionDetailsFromParams(CreateAuctionDetailsParams{
		AuctionDuration: constants.Uint24Max,
		InitialRateBump: constants.Uint24Max,
		Points:          []AuctionPointInput{{Coefficient: constants.Uint24Max, Delay: math.MaxUint16}},
		GasCost:         GasCostInput{GasBumpEstimate: constants.Uint24Max, GasPriceEstimate: "4294967295"},
	})
	require.NoError(t, err)
	require.Equal(t, actual.Duration, fromParams.Duration)
	require.Equal(t, actual.InitialRateBump, fromParams.InitialRateBump)
	require.Equal(t, actual.Points, fromParams.Points)
	require.Equal(t, actual.GasCost, fromParams.GasCost)

	decoded, err := DecodeAuctionDetails(actual.EncodeWithoutPointCount())
	require.NoError(t, err)
	require.Equal(t, actual, decoded)

	preset.AuctionDuration++
	_, err = CreateAuctionDetailsFromPreset(&preset, 0)
	require.Error(t, err)

	point.Coefficient++
	_, err = NewAuctionDetails(actual.StartTime, 60, 0, []AuctionPoint{point}, gas)
	require.Error(t, err)

	preset.AuctionDuration = 60
	preset.Points[0] = point
	_, err = CreateAuctionDetailsFromPreset(&preset, 0)
	require.Error(t, err)
}
