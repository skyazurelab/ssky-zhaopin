// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { ActivitiesSummary, AdminCommissionRecord, CommissionRecord, CommissionScene, CommissionStatus, DistributionSummary, LiveReserveResult, LiveRoom, LiveRoomStatus, LiveRoomSummary, LiveRoomUpsertRequest, RedPacket, RedPacketClaimResult, RedPacketStatus, RedPacketUpsertRequest } from './types';

export interface ApiListLiveRoomsArgs {
  query?: {
    status?: LiveRoomStatus;
    page?: number;
    page_size?: number;
  };
}

export function apiListLiveRooms(client: Client, args: ApiListLiveRoomsArgs = {}): Promise<{
  list: LiveRoomSummary[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/live-rooms`, { query: args.query });
}

export interface ApiGetLiveRoomArgs {
  id: number;
}

export function apiGetLiveRoom(client: Client, args: ApiGetLiveRoomArgs): Promise<LiveRoom> {
  return client.request("GET", `/api/v1/live-rooms/${args.id}`);
}

export interface ApiReserveLiveRoomArgs {
  id: number;
}

export function apiReserveLiveRoom(client: Client, args: ApiReserveLiveRoomArgs): Promise<LiveReserveResult> {
  return client.request("POST", `/api/v1/live-rooms/${args.id}/reserve`);
}

export interface ApiListRedPacketsArgs {
  query?: {
    status?: RedPacketStatus;
    page?: number;
    page_size?: number;
  };
}

export function apiListRedPackets(client: Client, args: ApiListRedPacketsArgs = {}): Promise<{
  list: RedPacket[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/red-packets`, { query: args.query });
}

export interface ApiClaimRedPacketArgs {
  id: number;
}

export function apiClaimRedPacket(client: Client, args: ApiClaimRedPacketArgs): Promise<RedPacketClaimResult> {
  return client.request("POST", `/api/v1/red-packets/${args.id}/claim`);
}

export function apiGetDistribution(client: Client): Promise<DistributionSummary> {
  return client.request("GET", `/api/v1/distribution`);
}

export interface ApiListDistributionRecordsArgs {
  query?: {
    status?: CommissionStatus;
    page?: number;
    page_size?: number;
  };
}

export function apiListDistributionRecords(client: Client, args: ApiListDistributionRecordsArgs = {}): Promise<{
  list: CommissionRecord[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/api/v1/distribution/records`, { query: args.query });
}

export function apiGetActivitiesSummary(client: Client): Promise<ActivitiesSummary> {
  return client.request("GET", `/api/v1/activities/summary`);
}

export interface AdminListLiveRoomsArgs {
  query?: {
    status?: LiveRoomStatus;
    keyword?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListLiveRooms(client: Client, args: AdminListLiveRoomsArgs = {}): Promise<{
  list: LiveRoomSummary[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/live-rooms`, { query: args.query });
}

export interface AdminCreateLiveRoomArgs {
  body: LiveRoomUpsertRequest;
}

export function adminCreateLiveRoom(client: Client, args: AdminCreateLiveRoomArgs): Promise<LiveRoom> {
  return client.request("POST", `/admin/v1/live-rooms`, { body: args.body });
}

export interface AdminUpdateLiveRoomArgs {
  id: number;
  body: LiveRoomUpsertRequest;
}

export function adminUpdateLiveRoom(client: Client, args: AdminUpdateLiveRoomArgs): Promise<LiveRoom> {
  return client.request("PATCH", `/admin/v1/live-rooms/${args.id}`, { body: args.body });
}

export interface AdminListRedPacketsArgs {
  query?: {
    status?: RedPacketStatus;
    page?: number;
    page_size?: number;
  };
}

export function adminListRedPackets(client: Client, args: AdminListRedPacketsArgs = {}): Promise<{
  list: RedPacket[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/red-packets`, { query: args.query });
}

export interface AdminCreateRedPacketArgs {
  body: RedPacketUpsertRequest;
}

export function adminCreateRedPacket(client: Client, args: AdminCreateRedPacketArgs): Promise<RedPacket> {
  return client.request("POST", `/admin/v1/red-packets`, { body: args.body });
}

export interface AdminUpdateRedPacketArgs {
  id: number;
  body: RedPacketUpsertRequest;
}

export function adminUpdateRedPacket(client: Client, args: AdminUpdateRedPacketArgs): Promise<RedPacket> {
  return client.request("PATCH", `/admin/v1/red-packets/${args.id}`, { body: args.body });
}

export interface AdminListDistributionRecordsArgs {
  query?: {
    status?: CommissionStatus;
    scene?: CommissionScene;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListDistributionRecords(client: Client, args: AdminListDistributionRecordsArgs = {}): Promise<{
  list: AdminCommissionRecord[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/distribution/records`, { query: args.query });
}
