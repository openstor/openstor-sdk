/*
 * MinIO Go Library for Amazon S3 Compatible Cloud Storage
 * Copyright 2019-2020 MinIO, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package openstor

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/openstor/openstor-sdk/v8/pkg/s3utils"
)

const (
	amzObjectLockEventHold              = "X-Amz-Object-Lock-Event-Hold"
	amzObjectLockEventHoldDurationDays  = "X-Amz-Object-Lock-Event-Hold-Duration-Days"
	amzObjectLockEventHoldDurationYears = "X-Amz-Object-Lock-Event-Hold-Duration-Years"
)

// EventHoldStatus is the object event-hold state.
type EventHoldStatus string

const (
	// EventHoldEnabled enables event-based retention.
	EventHoldEnabled EventHoldStatus = "ON"
	// EventHoldDisabled releases event-based retention.
	EventHoldDisabled EventHoldStatus = "OFF"
)

// String returns the wire representation of the event-hold state.
func (s EventHoldStatus) String() string { return string(s) }

// IsValid reports whether the event-hold state is supported.
func (s EventHoldStatus) IsValid() bool { return s == EventHoldEnabled || s == EventHoldDisabled }

// EventHoldDuration contains exactly one event-hold duration unit.
type EventHoldDuration struct {
	Days  *uint `xml:"Days,omitempty"`
	Years *uint `xml:"Years,omitempty"`
}

func validateEventHoldDuration(duration *EventHoldDuration) error {
	if duration == nil {
		return fmt.Errorf("event hold duration must be set")
	}
	if (duration.Days == nil) == (duration.Years == nil) {
		return fmt.Errorf("exactly one of event hold duration days and years must be set")
	}
	if duration.Days != nil && (*duration.Days == 0 || *duration.Days > 36500) {
		return fmt.Errorf("event hold duration days must be between 1 and 36500")
	}
	if duration.Years != nil && (*duration.Years == 0 || *duration.Years > 100) {
		return fmt.Errorf("event hold duration years must be between 1 and 100")
	}
	return nil
}

func validateObjectEventHold(status *EventHoldStatus, duration *EventHoldDuration) error {
	if status != nil && !status.IsValid() {
		return fmt.Errorf("invalid event hold status `%v`", *status)
	}
	if status == nil {
		if duration != nil {
			return fmt.Errorf("event hold status must be set with a duration")
		}
		return nil
	}
	if *status == EventHoldDisabled {
		if duration != nil {
			return fmt.Errorf("event hold duration cannot be set when event hold is OFF")
		}
		return nil
	}
	return validateEventHoldDuration(duration)
}

// objectRetention - object retention specified in
// https://docs.aws.amazon.com/AmazonS3/latest/API/Type_API_ObjectLockConfiguration.html
type objectRetention struct {
	XMLNS             string             `xml:"xmlns,attr,omitempty"`
	XMLName           xml.Name           `xml:"Retention"`
	Mode              RetentionMode      `xml:"Mode,omitempty"`
	RetainUntilDate   *time.Time         `type:"timestamp" timestampFormat:"iso8601" xml:"RetainUntilDate,omitempty"`
	EventHold         EventHoldStatus    `xml:"EventHold,omitempty"`
	EventHoldDuration *EventHoldDuration `xml:"EventHoldDuration,omitempty"`
}

func newObjectRetention(mode *RetentionMode, date *time.Time) (*objectRetention, error) {
	objectRetention := &objectRetention{}

	if date != nil && !date.IsZero() {
		utc := date.UTC()
		objectRetention.RetainUntilDate = &utc
	}
	if mode != nil {
		if !mode.IsValid() {
			return nil, fmt.Errorf("invalid retention mode `%v`", mode)
		}
		objectRetention.Mode = *mode
	}

	return objectRetention, nil
}

func newObjectRetentionWithEventHold(mode *RetentionMode, date *time.Time, status *EventHoldStatus, duration *EventHoldDuration) (*objectRetention, error) {
	retention, err := newObjectRetention(mode, date)
	if err != nil {
		return nil, err
	}
	if err = validateObjectEventHold(status, duration); err != nil {
		return nil, err
	}
	if status != nil {
		retention.EventHold = *status
	}
	retention.EventHoldDuration = duration
	return retention, nil
}

// PutObjectRetentionOptions represents options specified by user for PutObject call
type PutObjectRetentionOptions struct {
	GovernanceBypass  bool
	Mode              *RetentionMode
	RetainUntilDate   *time.Time
	EventHold         *EventHoldStatus
	EventHoldDuration *EventHoldDuration
	VersionID         string
}

// PutObjectRetention sets the retention configuration for an object and specific version.
// Object retention prevents an object version from being deleted or overwritten for a specified period.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - bucketName: Name of the bucket
//   - objectName: Name of the object
//   - opts: Options including Mode (GOVERNANCE or COMPLIANCE), RetainUntilDate, optional VersionID, and GovernanceBypass
//
// Returns an error if the operation fails or if the retention settings are invalid.
func (c *Client) PutObjectRetention(ctx context.Context, bucketName, objectName string, opts PutObjectRetentionOptions) error {
	// Input validation.
	if err := s3utils.CheckValidBucketName(bucketName); err != nil {
		return err
	}

	if err := s3utils.CheckValidObjectName(objectName); err != nil {
		return err
	}

	// Get resources properly escaped and lined up before
	// using them in http request.
	urlValues := make(url.Values)
	urlValues.Set("retention", "")

	if opts.VersionID != "" {
		urlValues.Set("versionId", opts.VersionID)
	}

	retention, err := newObjectRetentionWithEventHold(opts.Mode, opts.RetainUntilDate, opts.EventHold, opts.EventHoldDuration)
	if err != nil {
		return err
	}

	retentionData, err := xml.Marshal(retention)
	if err != nil {
		return err
	}

	// Build headers.
	headers := make(http.Header)

	if opts.GovernanceBypass {
		// Set the bypass goverenance retention header
		headers.Set(amzBypassGovernance, "true")
	}

	reqMetadata := requestMetadata{
		bucketName:       bucketName,
		objectName:       objectName,
		queryValues:      urlValues,
		contentBody:      bytes.NewReader(retentionData),
		contentLength:    int64(len(retentionData)),
		contentMD5Base64: sumMD5Base64(retentionData),
		contentSHA256Hex: sum256Hex(retentionData),
		customHeader:     headers,
	}

	// Execute PUT Object Retention.
	resp, err := c.executeMethod(ctx, http.MethodPut, reqMetadata)
	defer closeResponse(resp)
	if err != nil {
		return err
	}
	if resp != nil {
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
			return httpRespToErrorResponse(resp, bucketName, objectName)
		}
	}
	return nil
}

// GetObjectRetention retrieves the retention configuration for an object and specific version.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - bucketName: Name of the bucket
//   - objectName: Name of the object
//   - versionID: Optional version ID to target a specific version (empty string for current version)
//
// Returns the retention mode (GOVERNANCE or COMPLIANCE), retain-until date, and any error.
func (c *Client) GetObjectRetention(ctx context.Context, bucketName, objectName, versionID string) (mode *RetentionMode, retainUntilDate *time.Time, err error) {
	mode, retainUntilDate, _, _, err = c.GetObjectRetentionWithEventHold(ctx, bucketName, objectName, versionID)
	return mode, retainUntilDate, err
}

// GetObjectRetentionWithEventHold retrieves fixed and event-based retention
// for an object or a specific object version.
func (c *Client) GetObjectRetentionWithEventHold(ctx context.Context, bucketName, objectName, versionID string) (mode *RetentionMode, retainUntilDate *time.Time, eventHold *EventHoldStatus, eventHoldDuration *EventHoldDuration, err error) {
	// Input validation.
	if err := s3utils.CheckValidBucketName(bucketName); err != nil {
		return nil, nil, nil, nil, err
	}

	if err := s3utils.CheckValidObjectName(objectName); err != nil {
		return nil, nil, nil, nil, err
	}
	urlValues := make(url.Values)
	urlValues.Set("retention", "")
	if versionID != "" {
		urlValues.Set("versionId", versionID)
	}
	// Execute GET on bucket to list objects.
	resp, err := c.executeMethod(ctx, http.MethodGet, requestMetadata{
		bucketName:       bucketName,
		objectName:       objectName,
		queryValues:      urlValues,
		contentSHA256Hex: emptySHA256Hex,
	})
	defer closeResponse(resp)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if resp != nil {
		if resp.StatusCode != http.StatusOK {
			return nil, nil, nil, nil, httpRespToErrorResponse(resp, bucketName, objectName)
		}
	}
	retention := &objectRetention{}
	if err = xml.NewDecoder(resp.Body).Decode(retention); err != nil {
		return nil, nil, nil, nil, err
	}

	if retention.EventHold != "" {
		status := retention.EventHold
		eventHold = &status
	}
	return &retention.Mode, retention.RetainUntilDate, eventHold, retention.EventHoldDuration, nil
}
