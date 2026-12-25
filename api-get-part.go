/*
 * MinIO Go Library for Amazon S3 Compatible Cloud Storage
 * Copyright 2026 MinIO, Inc.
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
	"context"
	"io"
	"net/http"

	"github.com/openstor/openstor-sdk/v8/pkg/encrypt"
	"github.com/openstor/openstor-sdk/v8/pkg/s3utils"
)

// GetPartOptions specifies the part, optional version, byte range and checksum
// mode for GetPart. SetRange selects a range within the part.
type GetPartOptions = GetObjectOptions

// GetPartResult contains a streamed part and its response metadata. Body must
// be closed by the caller.
type GetPartResult struct {
	Body                  io.ReadCloser
	ETag                  string
	VersionID             string
	ChecksumAlgorithm     string
	ChecksumType          string
	MultipartUploadStatus string
	Size                  int64
}

// GetPart retrieves one part of an in-progress or completed multipart upload.
// SSE-C is not supported by the S3 GetPart contract.
func (c *Client) GetPart(ctx context.Context, bucketName, objectName, uploadID string, opts GetPartOptions) (*GetPartResult, error) {
	if err := s3utils.CheckValidBucketName(bucketName); err != nil {
		return nil, err
	}
	if err := s3utils.CheckValidObjectName(objectName); err != nil {
		return nil, err
	}
	if uploadID == "" {
		return nil, errInvalidArgument("UploadID cannot be empty.")
	}
	if opts.PartNumber < 1 || opts.PartNumber > 10000 {
		return nil, errInvalidArgument("Part number must be between 1 and 10000.")
	}
	if opts.ServerSideEncryption != nil && opts.ServerSideEncryption.Type() == encrypt.SSEC {
		return nil, errInvalidArgument("SSE-C is not supported for GetPart.")
	}

	queryValues := opts.toQueryValues()
	queryValues.Set("part", "")
	queryValues.Set("uploadId", uploadID)
	resp, err := c.executeMethod(ctx, http.MethodGet, requestMetadata{
		bucketName:       bucketName,
		objectName:       objectName,
		queryValues:      queryValues,
		customHeader:     opts.Header(),
		contentSHA256Hex: emptySHA256Hex,
	})
	if err != nil {
		closeResponse(resp)
		return nil, err
	}
	if resp == nil {
		return nil, errInvalidArgument("Empty HTTP response for GetPart.")
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		err := httpRespToErrorResponse(resp, bucketName, objectName)
		closeResponse(resp)
		return nil, err
	}

	return &GetPartResult{
		Body:                  resp.Body,
		ETag:                  trimEtag(resp.Header.Get("ETag")),
		VersionID:             resp.Header.Get(amzVersionID),
		ChecksumAlgorithm:     resp.Header.Get(amzChecksumAlgo),
		ChecksumType:          resp.Header.Get(amzChecksumMode),
		MultipartUploadStatus: resp.Header.Get("x-amz-multipart-upload-status"),
		Size:                  resp.ContentLength,
	}, nil
}
