package nighthawk

import (
	"math"
	"testing"
	"time"

	nighthawk_client "github.com/layer5io/nighthawk-go/pkg/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestRenderFortioDurationHistogram(t *testing.T) {
	durationPercentile := func(percentile float64, count uint64, d time.Duration) *nighthawk_client.Percentile {
		return &nighthawk_client.Percentile{
			Percentile:   percentile,
			Count:        count,
			DurationType: &nighthawk_client.Percentile_Duration{Duration: durationpb.New(d)},
		}
	}
	rawPercentile := func(percentile float64, count uint64, value float64) *nighthawk_client.Percentile {
		return &nighthawk_client.Percentile{
			Percentile:   percentile,
			Count:        count,
			DurationType: &nighthawk_client.Percentile_RawValue{RawValue: value},
		}
	}

	tests := []struct {
		name       string
		stat       *nighthawk_client.Statistic
		wantSum    float64
		wantStarts []float64
	}{
		{
			name: "latency with a mean below one second",
			stat: &nighthawk_client.Statistic{
				Count:    10,
				MeanType: &nighthawk_client.Statistic_Mean{Mean: durationpb.New(250 * time.Millisecond)},
				Percentiles: []*nighthawk_client.Percentile{
					durationPercentile(0, 1, 125*time.Millisecond),
					durationPercentile(0.5, 5, 250*time.Millisecond),
					durationPercentile(1, 10, 500*time.Millisecond),
				},
			},
			wantSum:    2.5,
			wantStarts: []float64{0.125, 0.125, 0.25},
		},
		{
			name: "raw sizes with a fractional mean",
			stat: &nighthawk_client.Statistic{
				Count:    4,
				MeanType: &nighthawk_client.Statistic_RawMean{RawMean: 100.5},
				Percentiles: []*nighthawk_client.Percentile{
					rawPercentile(0, 2, 100),
					rawPercentile(1, 4, 101),
				},
			},
			wantSum:    402,
			wantStarts: []float64{100, 100},
		},
		{
			name: "no samples",
			stat: &nighthawk_client.Statistic{},
		},
		{
			name: "no samples with a NaN mean",
			stat: &nighthawk_client.Statistic{
				MeanType: &nighthawk_client.Statistic_RawMean{RawMean: math.NaN()},
			},
			wantSum: math.NaN(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderFortioDurationHistogram(tt.stat)
			// NaN never equals itself, so it needs its own check.
			bothNaN := math.IsNaN(got.GetSum()) && math.IsNaN(tt.wantSum)
			if got.GetSum() != tt.wantSum && !bothNaN {
				t.Errorf("Sum = %v, want %v", got.GetSum(), tt.wantSum)
			}
			if len(got.GetData()) != len(tt.wantStarts) {
				t.Fatalf("len(Data) = %d, want %d", len(got.GetData()), len(tt.wantStarts))
			}
			for i, want := range tt.wantStarts {
				if start := got.GetData()[i].GetStart(); start != want {
					t.Errorf("Data[%d].Start = %v, want %v", i, start, want)
				}
			}
		})
	}
}
