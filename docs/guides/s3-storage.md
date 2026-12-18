# Configure S3 Storage

Use an existing AWS S3 bucket or run MinIO or RustFS alongside the Storage container. The Operator still creates a Storage PVC with all three options.

If you only need to connect an S3 client, use `/storage/v1/s3` with the [Storage credentials](../reference/secrets.md#database-and-component-credentials). This endpoint works with the default file backend. Its credentials are separate from the credentials Storage uses to access the backend bucket.

!!! warning "Existing objects"
    Changing the backend does not copy existing objects. Plan a separate data migration before switching a project that already contains files.

## Choose a backend

Create the Secret named in your chosen example. The comments show the required keys. Replace `<namespace>` with `supabase-project` and keep credentials out of shell history, Git, and Helm values.

Merge **one** example into `project-values.yaml`. Helm replaces the entire `storage.config` list, so keep any additional settings you need, including `FILE_SIZE_LIMIT`.

=== "AWS S3"

    Create the bucket and grant your IAM identity permission to list the bucket and read, write, and delete objects. Set `GLOBAL_S3_BUCKET` and `REGION` to match the bucket.

    ```yaml title="aws-s3.yaml"
    --8<-- "aws-s3.yaml"
    ```

=== "MinIO"

    Use Kubernetes 1.29 or later with native sidecars enabled. MinIO stores its data on the Storage PVC. An init container creates the bucket before Storage starts.

    ```yaml title="minio.yaml"
    --8<-- "minio.yaml"
    ```

=== "RustFS"

    Use Kubernetes 1.29 or later with native sidecars enabled. RustFS stores its data on the Storage PVC. An init container creates the bucket before Storage starts.

    ```yaml title="rustfs.yaml"
    --8<-- "rustfs.yaml"
    ```

## Verify a new upload

[Apply the changes](../configuration.md#apply-changes) and wait for Storage to finish rolling out.

```bash
kubectl -n supabase-project rollout status statefulset/supabase-project-storage
```

In Studio, open **Storage**, create a bucket, and upload a small file. Download it again and confirm that the object appears in the backend bucket. If the upload fails, check the Storage container logs for permission, bucket, or region errors.

See [S3 authentication](https://supabase.com/docs/guides/storage/s3/authentication) for client access options.
