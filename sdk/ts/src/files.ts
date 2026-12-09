// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { FileObject, FilePage, FilePurpose, PresignRequest, PresignResult } from './types';

export interface UploadFileArgs {
  body: FormData;
}

export function uploadFile(client: Client, args: UploadFileArgs): Promise<FileObject> {
  return client.request("POST", `/files/v1/uploads`, { body: args.body });
}

export interface PresignFileUploadArgs {
  body: PresignRequest;
}

export function presignFileUpload(client: Client, args: PresignFileUploadArgs): Promise<PresignResult> {
  return client.request("POST", `/files/v1/uploads/presign`, { body: args.body });
}

export interface CompleteFileUploadArgs {
  id: number;
}

export function completeFileUpload(client: Client, args: CompleteFileUploadArgs): Promise<FileObject> {
  return client.request("POST", `/files/v1/uploads/${args.id}/complete`);
}

export interface GetFileArgs {
  id: number;
}

export function getFile(client: Client, args: GetFileArgs): Promise<FileObject> {
  return client.request("GET", `/files/v1/uploads/${args.id}`);
}

export interface DeleteFileArgs {
  id: number;
}

export function deleteFile(client: Client, args: DeleteFileArgs): Promise<void> {
  return client.request("DELETE", `/files/v1/uploads/${args.id}`);
}

export interface AdminListFilesArgs {
  query?: {
    purpose?: FilePurpose;
    keyword?: string;
    owner_type?: "admin" | "company" | "app" | "platform";
    page?: number;
    page_size?: number;
  };
}

export function adminListFiles(client: Client, args: AdminListFilesArgs = {}): Promise<FilePage> {
  return client.request("GET", `/admin/v1/files`, { query: args.query });
}

export interface AdminDeleteFileArgs {
  id: number;
}

export function adminDeleteFile(client: Client, args: AdminDeleteFileArgs): Promise<void> {
  return client.request("DELETE", `/admin/v1/files/${args.id}`);
}
