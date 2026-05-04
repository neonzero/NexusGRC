# ADR-006: MinIO Evidence Storage

## Status
Accepted

## Context
Evidence is a core differentiator and needs a local object storage path.

## Decision
Use MinIO locally and expose presigned-style upload/download URL APIs. Keep S3-compatible storage as the production extraction path.

## Consequences
Evidence workflows become testable in the MVP while production signing and bucket policy hardening remain future work.
