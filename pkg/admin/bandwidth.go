/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package admin

// BandwidthDetails describes a bucket's measured bandwidth.
type BandwidthDetails struct {
	LimitInBytesPerSecond            int64   `json:"limitInBits"`
	CurrentBandwidthInBytesPerSecond float64 `json:"currentBandwidth"`
}

// BandwidthReport captures bandwidth details for all buckets.
type BandwidthReport struct {
	BucketStats map[string]BandwidthDetails `json:"bucketStats,omitempty"`
}
