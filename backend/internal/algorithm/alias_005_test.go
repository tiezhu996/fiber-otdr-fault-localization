package algorithm

import (
	"reflect"
	"testing"
)

func TestMovingMedianDoesNotMutateInput(t *testing.T) {
	points := []float64{10, 12, 11, 13, 10, 9, 8, 12, 14, 13, 11, 10, 12, 13, 14, 15, 14, 13, 12, 11}
	original := append([]float64(nil), points...)
	if _, err := MovingMedian(points, 5); err != nil {
		t.Fatalf("moving median: %v", err)
	}
	if !reflect.DeepEqual(points, original) {
		t.Fatalf("MovingMedian mutated its input:\n got=%v\nwant=%v", points, original)
	}
}

func TestMovingAverageDoesNotMutateInput(t *testing.T) {
	points := []float64{10, 12, 11, 13, 10, 9, 8, 12, 14, 13, 11, 10, 12, 13, 14, 15, 14, 13, 12, 11}
	original := append([]float64(nil), points...)
	if _, err := MovingAverage(points, 5); err != nil {
		t.Fatalf("moving average: %v", err)
	}
	if !reflect.DeepEqual(points, original) {
		t.Fatalf("MovingAverage mutated its input:\n got=%v\nwant=%v", points, original)
	}
}

func TestEstimateNoiseFloorDoesNotMutateInput(t *testing.T) {
	points := []float64{10, 12, 11, 13, 10, 9, 8, 12, 14, 13, 11, 10, 12, 13, 14, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6}
	original := append([]float64(nil), points...)
	if _, err := EstimateNoiseFloor(points); err != nil {
		t.Fatalf("noise floor: %v", err)
	}
	if !reflect.DeepEqual(points, original) {
		t.Fatalf("EstimateNoiseFloor mutated its input:\n got=%v\nwant=%v", points, original)
	}
}

func TestMergePeaksKeepsInputIntact(t *testing.T) {
	peaks := []Peak{{Index: 5, Magnitude: 3, Direction: 1}, {Index: 6, Magnitude: 4, Direction: 1}, {Index: 20, Magnitude: 2, Direction: -1}}
	original := append([]Peak(nil), peaks...)
	merged, err := MergePeaks(peaks, 3)
	if err != nil {
		t.Fatalf("merge peaks: %v", err)
	}
	if !reflect.DeepEqual(peaks, original) {
		t.Fatalf("MergePeaks mutated its input:\n got=%v\nwant=%v", peaks, original)
	}
	if len(merged) != 2 {
		t.Fatalf("expected 2 merged peaks, got %d: %#v", len(merged), merged)
	}
	if merged[0].Index != 6 || merged[0].Magnitude != 4 {
		t.Fatalf("merged peak should keep the larger magnitude at index 6, got %#v", merged[0])
	}
	if merged[1].Index != 20 {
		t.Fatalf("second merged peak should be index 20, got %#v", merged[1])
	}
}

func TestMovingAverageRejectsOversizedWindow(t *testing.T) {
	points := []float64{10, 12, 11, 13, 10, 9, 8, 12, 14, 13, 11, 10, 12, 13, 14, 15, 14, 13, 12, 11}
	if _, err := MovingAverage(points, 1000); err == nil {
		t.Fatalf("window larger than sample count must be rejected")
	}
}
