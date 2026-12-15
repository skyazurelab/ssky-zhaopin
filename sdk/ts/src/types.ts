// 由 tools/sdk/gen_ts.py 生成，请勿手改。

// ---- activities.yaml ----
export type LiveRoomStatus = "scheduled" | "live" | "ended" | "cancelled";

export interface LiveRoomSummary {
  id: number;
  title: string;
  host_name?: string | null;
  cover_url?: string | null;
  start_at: string;
  end_at: string;
  status: LiveRoomStatus;
  reserve_count?: number;
  viewer_count?: number;
}

export type LiveRoom = LiveRoomSummary & ({
  description?: string | null;
  playback_url?: string | null;
  jobs?: LiveJobRef[];
  reserved?: boolean;
});

export interface LiveJobRef {
  id: number;
  title: string;
  company_name?: string | null;
  city_name?: string | null;
  salary_text?: string | null;
}

export interface LiveRoomUpsertRequest {
  title?: string;
  host_name?: string;
  cover_url?: string;
  start_at?: string;
  end_at?: string;
  description?: string;
  job_post_ids?: number[];
  playback_url?: string | null;
  status?: LiveRoomStatus;
}

export interface LiveReserveResult {
  live_room_id: number;
  reserved: boolean;
  reserved_at?: string | null;
}

export type RedPacketStatus = "scheduled" | "active" | "ended" | "disabled";

export interface RedPacket {
  id: number;
  title: string;
  amount_total_cent: number;
  amount_remaining_cent: number;
  per_user_min_cent?: number;
  per_user_max_cent?: number;
  start_at: string;
  end_at: string;
  status: RedPacketStatus;
  claim_count?: number;
  my_claimed_amount_cent?: number | null;
}

export interface RedPacketUpsertRequest {
  title?: string;
  amount_total_cent?: number;
  per_user_min_cent?: number;
  per_user_max_cent?: number;
  start_at?: string;
  end_at?: string;
  status?: RedPacketStatus;
}

export interface RedPacketClaimResult {
  claim_id: number;
  packet_id: number;
  amount_cent: number;
  claimed_at: string;
  balance_cent?: number | null;
}

export type CommissionStatus = "pending" | "settled" | "cancelled";

export type CommissionScene = "invite_register" | "invite_purchase" | "activity";

export interface DistributionSummary {
  enabled: boolean;
  invite_code?: string | null;
  invite_url?: string | null;
  invited_count: number;
  registered_count: number;
  commission_total_cent: number;
  commission_pending_cent?: number;
  commission_settled_cent?: number;
}

export interface CommissionRecord {
  id: number;
  scene: CommissionScene;
  invitee_name?: string | null;
  amount_cent: number;
  status: CommissionStatus;
  created_at: string;
  settled_at?: string | null;
}

export type AdminCommissionRecord = CommissionRecord & ({
  inviter?: UserSummary;
  order_no?: string | null;
});

export interface ActivitiesSummary {
  live_rooms: LiveRoomSummary[];
  job_fairs: JobFairSummary[];
  red_packets: RedPacket[];
}

export type LiveRoomPageEnvelope = Envelope & {
  data?: {
  list: LiveRoomSummary[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type LiveRoomDetailEnvelope = Envelope & {
  data?: LiveRoom;
};

export type LiveReserveEnvelope = Envelope & {
  data?: LiveReserveResult;
};

export type RedPacketPageEnvelope = Envelope & {
  data?: {
  list: RedPacket[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type RedPacketEnvelope = Envelope & {
  data?: RedPacket;
};

export type RedPacketClaimEnvelope = Envelope & {
  data?: RedPacketClaimResult;
};

export type DistributionEnvelope = Envelope & {
  data?: DistributionSummary;
};

export type CommissionPageEnvelope = Envelope & {
  data?: {
  list: CommissionRecord[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AdminCommissionPageEnvelope = Envelope & {
  data?: {
  list: AdminCommissionRecord[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type ActivitiesSummaryEnvelope = Envelope & {
  data?: ActivitiesSummary;
};

// ---- admin-users.yaml ----
export type AdminUserStatus = "active" | "disabled" | "locked";

export interface AdminUserRole {
  id: number;
  code: string;
  name: string;
}

export interface AdminUser {
  id: number;
  username: string;
  name: string;
  phone?: string | null;
  email?: string | null;
  status: AdminUserStatus;
  roles: AdminUserRole[];
  last_login_at?: string | null;
  created_at: string;
}

export type AdminUserCreateResult = AdminUser & ({
  initial_password?: string | null;
});

export interface AdminUserCreateRequest {
  username: string;
  name: string;
  phone: string;
  email?: string;
  password?: string;
  role_ids: number[];
}

export interface AdminUserUpdateRequest {
  name?: string;
  phone?: string;
  email?: string | null;
  role_ids?: number[];
}

export interface AdminUserStatusRequest {
  status: "active" | "disabled";
  reason?: string;
}

export interface Role {
  id: number;
  code: string;
  name: string;
  description?: string | null;
  is_system: boolean;
  user_count?: number;
  permission_codes: string[];
  created_at?: string;
}

export interface RoleUpsertRequest {
  code?: string;
  name?: string;
  description?: string | null;
  permission_codes?: string[];
}

export interface PermissionNode {
  code: string;
  name: string;
  type: "menu" | "action";
  children?: PermissionNode[];
}

export interface MenuItem {
  id: number;
  parent_id?: number | null;
  name: string;
  path: string;
  icon?: string | null;
  sort?: number;
  children?: MenuItem[];
}

export type AdminUserPageEnvelope = Envelope & {
  data?: {
  list: AdminUser[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AdminUserEnvelope = Envelope & {
  data?: AdminUser;
};

export type AdminUserCreateEnvelope = Envelope & {
  data?: AdminUserCreateResult;
};

export type RoleListEnvelope = Envelope & {
  data?: {
  list: Role[];
};
};

export type RoleEnvelope = Envelope & {
  data?: Role;
};

export type PermissionTreeEnvelope = Envelope & {
  data?: {
  list: PermissionNode[];
};
};

export type MenuListEnvelope = Envelope & {
  data?: {
  list: MenuItem[];
};
};

// ---- agreements.yaml ----
export type AgreementCode = string;

export type AgreementStatus = "draft" | "published" | "archived";

export interface AgreementBrief {
  id: number;
  code: AgreementCode;
  title: string;
  version: number;
  effective_at: string;
  requires_consent: boolean;
}

export type Agreement = AgreementBrief & ({
  summary?: string | null;
  content: string;
  status: AgreementStatus;
  change_note?: string | null;
  published_at?: string | null;
  published_by?: UserSummary | null;
  created_at: string;
  updated_at: string;
});

export interface AgreementCreateRequest {
  code: AgreementCode;
  title: string;
  version?: number;
  summary?: string;
  content: string;
  requires_consent?: boolean;
  change_note?: string;
}

export interface AgreementUpdateRequest {
  title?: string;
  summary?: string | null;
  content?: string;
  requires_consent?: boolean;
  change_note?: string | null;
}

export type AgreementListEnvelope = Envelope & {
  data?: {
  list: AgreementBrief[];
};
};

export type AgreementPageEnvelope = Envelope & {
  data?: {
  list: Agreement[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AgreementEnvelope = Envelope & {
  data?: Agreement;
};

export type AgreementActionEnvelope = Envelope & {
  data?: {
  id: number;
  status: AgreementStatus;
  effective_at: string;
};
};

// ---- applications.yaml ----
export type ApplicationStatus = "submitted" | "viewed" | "communicating" | "interviewing" | "offered" | "rejected" | "withdrawn";

export type ApplicationSource = "miniapp" | "h5" | "web";

export interface JobRef {
  id: number;
  title: string;
  status?: JobPostStatus;
}

export interface ApplicationSummary {
  id: number;
  job: JobRef;
  company: CompanyBrief;
  status: ApplicationStatus;
  source?: ApplicationSource;
  candidate?: {
  user_id?: number;
  nickname?: string;
  avatar_url?: string | null;
  realname?: string | null;
  mobile_masked?: string | null;
};
  is_unread?: boolean;
  last_action_at?: string;
  created_at: string;
}

export interface ApplicationEvent {
  id?: number;
  from_status?: ApplicationStatus;
  to_status: ApplicationStatus;
  operator_type: "user" | "company" | "system";
  operator_name?: string | null;
  remark?: string | null;
  created_at: string;
}

export type ApplicationDetail = ApplicationSummary & ({
  resume_id?: number;
  user_remark?: string | null;
  company_remark?: string | null;
  resume?: {
  id?: number;
  title?: string;
  name?: string | null;
  gender?: string | null;
  age?: number | null;
  education_level?: string | null;
  experience_years?: number | null;
  expect_city?: string | null;
  expect_salary_min_cent?: number | null;
  attachment_url?: string | null;
} | null;
  events?: ApplicationEvent[];
});

export interface ApplicationCreateRequest {
  job_id: number;
  resume_id: number;
  remark?: string;
}

export interface ApplicationStatusUpdateRequest {
  status: "viewed" | "communicating" | "interviewing" | "offered" | "rejected";
  remark?: string;
}

export interface ApplicationListResult {
  list: ApplicationSummary[];
  total?: number;
  page: number;
  page_size: number;
  stats?: {
  submitted?: number;
  viewed?: number;
  communicating?: number;
  interviewing?: number;
  offered?: number;
  rejected?: number;
};
}

export type ApplicationListEnvelope = Envelope & {
  data?: ApplicationListResult;
};

export type ApplicationEnvelope = Envelope & {
  data?: ApplicationDetail;
};

export type ApplicationActionEnvelope = Envelope & {
  data?: {
  id: number;
  status: ApplicationStatus;
  last_action_at?: string;
};
};

// ---- articles.yaml ----
export type ArticleStatus = "draft" | "published" | "offline";

export type ArticleCategory = "news" | "guide" | "policy";

export interface ArticleSummary {
  id: number;
  category: ArticleCategory;
  title: string;
  summary?: string | null;
  cover_url?: string | null;
  author?: string;
  status: ArticleStatus;
  is_top?: boolean;
  sort?: number;
  view_count?: number;
  published_at: string | null;
  created_at?: string;
}

export type Article = ArticleSummary & {
  content?: string;
  updated_at?: string;
};

export interface ArticleCreateRequest {
  category: ArticleCategory;
  title: string;
  summary?: string;
  cover_url?: string;
  content: string;
  author?: string;
  is_top?: boolean;
  sort?: number;
  publish?: boolean;
}

export interface ArticleUpdateRequest {
  category?: ArticleCategory;
  title?: string;
  summary?: string;
  cover_url?: string;
  content?: string;
  author?: string;
  is_top?: boolean;
  sort?: number;
}

export interface ArticleListResult {
  list: ArticleSummary[];
  total?: number;
  page: number;
  page_size: number;
}

export type ArticleListEnvelope = Envelope & {
  data?: ArticleListResult;
};

export type ArticleEnvelope = Envelope & {
  data?: Article;
};

export type ArticleActionEnvelope = Envelope & ({
  data?: {
  id: number;
  status: ArticleStatus;
  published_at?: string | null;
};
});

// ---- auth.yaml ----
export interface MobileLoginRequest {
  mobile: string;
  password?: string;
  sms_code?: string;
}

export interface SmsCodeRequest {
  mobile: string;
  scene: "login" | "register" | "reset";
  captcha_token?: string;
}

export interface RegisterRequest {
  mobile: string;
  sms_code: string;
  password: string;
  nickname?: string;
  invite_code?: string;
}

export interface WechatLoginRequest {
  code: string;
  phone_code?: string;
  invite_code?: string;
}

export interface PasswordResetRequest {
  mobile: string;
  sms_code: string;
  new_password: string;
}

export interface AdminLoginRequest {
  username: string;
  password: string;
  captcha_token?: string;
}

export interface CompanyLoginRequest {
  mobile: string;
  password: string;
}

export interface CompanyRegisterRequest {
  mobile: string;
  sms_code: string;
  password: string;
  company_name: string;
  contact_name: string;
}

export interface PlatformLoginRequest {
  username: string;
  password: string;
  totp_code?: string;
}

export interface ImpersonationRequest {
  ticket: string;
}

export interface ImpersonationOperator {
  id: number;
  name: string;
}

export interface ImpersonationResult {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  scope: "tenant_admin" | "company";
  tenant: TenantSummary;
  user: UserSummary;
  readonly: boolean;
  impersonation_id: string;
  ticket_id: string;
  operator: ImpersonationOperator;
  expires_at: string;
}

export interface RefreshRequest {
  refresh_token: string;
}

export interface LogoutRequest {
  refresh_token?: string;
}

export interface LoginResult {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  scope: "user" | "tenant_admin" | "company" | "platform";
  tenant: TenantSummary;
  user: UserSummary;
}

export type RefreshResult = LoginResult & {
  readonly?: boolean;
  impersonation_id?: string;
  expires_at?: string;
};

export interface MeResult {
  user: UserSummary;
  tenant: TenantSummary;
  scope: "user" | "tenant_admin" | "company" | "platform";
  roles: string[];
  permissions: string[];
}

export interface SmsCodeResult {
  expires_in: number;
}

export type LoginEnvelope = Envelope & {
  data?: LoginResult;
};

export type RefreshEnvelope = Envelope & {
  data?: RefreshResult;
};

export type MeEnvelope = Envelope & {
  data?: MeResult;
};

export type SmsCodeEnvelope = Envelope & {
  data?: SmsCodeResult;
};

export type ProfileGender = "male" | "female" | "undisclosed";

export type JobStatus = "looking" | "open" | "not_looking";

export interface Profile {
  id: number;
  nickname: string;
  avatar_url?: string | null;
  gender: ProfileGender;
  birthday?: string | null;
  city?: CityBrief | null;
  email?: string | null;
  job_status: JobStatus;
  mobile_masked: string;
  updated_at: string;
}

export interface ProfileUpdateRequest {
  nickname: string;
  avatar_url?: string | null;
  gender: ProfileGender;
  birthday?: string | null;
  city?: CityBrief | null;
  email?: string | null;
  job_status: JobStatus;
}

export interface PasswordChangeRequest {
  old_password: string;
  new_password: string;
}

export type ProfileEnvelope = Envelope & {
  data?: Profile;
};

// ---- banners.yaml ----
export type BannerPosition = "home_top" | "home_middle" | "job_list" | "job_detail" | "company_list" | "article_list" | "splash" | "live_room" | "sidebar";

export type BannerClient = "all" | "app" | "web" | "miniprogram";

export type BannerLinkType = "none" | "job" | "company" | "article" | "page" | "url";

export type BannerStatus = "enabled" | "disabled";

export interface Banner {
  id: number;
  position: BannerPosition;
  client: BannerClient;
  title: string;
  subtitle?: string | null;
  image_url: string;
  link_type: BannerLinkType;
  link_value?: string | null;
  sort: number;
  status: BannerStatus;
  start_at?: string | null;
  end_at?: string | null;
  view_count?: number;
  click_count?: number;
  created_at: string;
  updated_at: string;
}

export interface BannerCreateRequest {
  position: BannerPosition;
  client: BannerClient;
  title: string;
  subtitle?: string;
  image_url: string;
  link_type: BannerLinkType;
  link_value?: string;
  sort?: number;
  start_at?: string | null;
  end_at?: string | null;
  status?: BannerStatus;
}

export interface BannerUpdateRequest {
  position?: BannerPosition;
  client?: BannerClient;
  title?: string;
  subtitle?: string | null;
  image_url?: string;
  link_type?: BannerLinkType;
  link_value?: string | null;
  sort?: number;
  start_at?: string | null;
  end_at?: string | null;
  status?: BannerStatus;
}

export interface PublicBannerListResult {
  list: Banner[];
  server_time: string;
}

export interface BannerPageResult {
  list: Banner[];
  total?: number;
  page: number;
  page_size: number;
}

export type PublicBannerListEnvelope = Envelope & {
  data?: PublicBannerListResult;
};

export type BannerPageEnvelope = Envelope & {
  data?: BannerPageResult;
};

export type BannerEnvelope = Envelope & {
  data?: Banner;
};

// ---- catalog.yaml ----
export type DictionaryGroup = "gender" | "education" | "experience" | "company_scale" | "financing_stage" | "salary_unit" | "job_status" | "application_status" | "interview_status" | "invoice_type" | "feedback_type" | "complaint_reason";

export interface DictionaryItem {
  value: string;
  label: string;
  sort: number;
  extra?: {
  [key: string]: unknown;
} | null;
}

export interface DictionaryResult {
  group: DictionaryGroup;
  list: DictionaryItem[];
}

export interface DictionaryReplaceRequest {
  items: DictionaryItem[];
}

export interface IndustryItem {
  id: number;
  name: string;
  icon?: string | null;
  hot?: boolean;
  sort: number;
  job_count?: number;
}

export interface JobCategoryNode {
  id: number;
  name: string;
  parent_id?: number | null;
  icon?: string | null;
  sort: number;
  job_count?: number;
  children?: JobCategoryNode[];
}

export interface Favorite {
  id: number;
  job: JobPostSummary;
  created_at: string;
}

export interface FavoriteResult {
  job_id: number;
  favorited: boolean;
}

export interface BrowseHistoryItem {
  id: number;
  job: JobPostSummary;
  viewed_at: string;
}

export interface BrowseHistoryClearResult {
  deleted: number;
}

export interface BrowseHistoryRecordRequest {
  job_id: number;
}

export type DictionaryEnvelope = Envelope & {
  data?: DictionaryResult;
};

export type IndustryListEnvelope = Envelope & {
  data?: {
  list: IndustryItem[];
};
};

export type JobCategoryTreeEnvelope = Envelope & {
  data?: {
  list: JobCategoryNode[];
};
};

export type FavoritePageEnvelope = Envelope & {
  data?: {
  list: Favorite[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type FavoriteEnvelope = Envelope & {
  data?: FavoriteResult;
};

export type BrowseHistoryPageEnvelope = Envelope & {
  data?: {
  list: BrowseHistoryItem[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type BrowseHistoryClearEnvelope = Envelope & {
  data?: BrowseHistoryClearResult;
};

export interface RegionItem {
  code: string;
  name: string;
  level: "province" | "city" | "district";
  parent_code?: string | null;
  has_children: boolean;
  sort?: number;
}

export type RegionListEnvelope = Envelope & {
  data?: {
  list: RegionItem[];
};
};

// ---- companies.yaml ----
export type CompanyStatus = "pending_review" | "active" | "rejected" | "disabled" | "closed";

export type CompanyScale = "under_20" | "20_99" | "100_499" | "500_999" | "1000_9999" | "over_10000";

export type FinancingStage = "none" | "angel" | "seed" | "series_a" | "series_b" | "series_c" | "ipo";

export interface CompanyImage {
  file_id: number;
  url: string;
  sort: number;
}

export interface CompanySummary {
  id: number;
  name: string;
  short_name?: string;
  logo_url?: string | null;
  industry?: IndustryBrief;
  scale?: CompanyScale;
  financing_stage?: FinancingStage;
  city?: CityBrief;
  verified: boolean;
  status: CompanyStatus;
  job_count?: number;
  created_at?: string;
}

export type CompanyProfile = CompanySummary & ({
  address?: string | null;
  geo?: {
  longitude?: number | null;
  latitude?: number | null;
};
  description?: string | null;
  benefit_tags?: string[];
  images?: CompanyImage[];
  auth_status?: "unsubmitted" | "pending_review" | "approved" | "rejected";
  updated_at?: string;
});

export interface CompanyDetail {
  company: CompanyProfile;
  active_job_count?: number;
  jobs: JobPostSummary[];
  is_favorite?: boolean | null;
}

export interface CompanyAuthInfo {
  status: "unsubmitted" | "pending_review" | "approved" | "rejected";
  license_no?: string | null;
  license_image_url?: string | null;
  legal_person?: string | null;
  company_type?: "limited" | "joint_stock" | "partnership" | "sole_proprietorship" | "other" | null;
  registered_capital_cent?: number | null;
  established_on?: string | null;
  contact_name?: string | null;
  contact_mobile?: string | null;
  remark?: string | null;
  submitted_at?: string | null;
  reviewed_at?: string | null;
  reviewer_name?: string | null;
}

export interface CompanyAuthSubmitRequest {
  license_no: string;
  license_image_file_id: number;
  legal_person: string;
  company_type?: "limited" | "joint_stock" | "partnership" | "sole_proprietorship" | "other";
  registered_capital_cent?: number;
  established_on?: string;
  contact_name: string;
  contact_mobile: string;
}

export interface CompanyProfileUpdateRequest {
  name?: string;
  short_name?: string;
  logo_file_id?: number;
  industry_id?: number;
  scale?: CompanyScale;
  financing_stage?: FinancingStage;
  city_code?: string;
  district_code?: string;
  address?: string;
  longitude?: number;
  latitude?: number;
  description?: string;
  benefit_tags?: string[];
  image_file_ids?: number[];
}

export interface CompanyMember {
  id: number;
  username: string;
  realname?: string;
  mobile_masked?: string;
  is_owner: boolean;
  status: "active" | "disabled";
  last_login_at?: string | null;
  created_at?: string;
}

export interface CompanyMemberCreateRequest {
  username: string;
  mobile: string;
  password: string;
  realname?: string;
}

export interface CompanyMemberUpdateRequest {
  realname?: string;
  status?: "active" | "disabled";
}

export type AdminCompany = CompanySummary & ({
  owner?: {
  id?: number;
  username?: string;
  realname?: string;
  mobile_masked?: string;
};
  license_no?: string | null;
  auth_status?: "unsubmitted" | "pending_review" | "approved" | "rejected";
  job_stats?: {
  total?: number;
  published?: number;
  pending_review?: number;
};
  package?: {
  name?: string;
  end_at?: string;
  job_post_remain?: number | null;
  job_refresh_remain?: number | null;
  resume_view_remain?: number | null;
} | null;
});

export interface AdminCompanyDetail {
  profile: CompanyProfile;
  owner?: {
  id?: number;
  username?: string;
  realname?: string;
  mobile_masked?: string;
  last_login_at?: string | null;
};
  auth: CompanyAuthInfo;
  job_stats?: {
  total?: number;
  published?: number;
  pending_review?: number;
  offline?: number;
};
  package?: {
  name?: string;
  end_at?: string;
  job_post_remain?: number | null;
  job_refresh_remain?: number | null;
  resume_view_remain?: number | null;
} | null;
  created_at?: string;
}

export interface CompanyReviewRequest {
  remark?: string;
}

export interface CompanyBatchReviewRequest {
  action: "approve" | "reject";
  company_ids: number[];
  remark?: string;
}

export interface BatchReviewResult {
  succeeded: number;
  failed: number;
  results: {
  id: number;
  ok: boolean;
  code?: number;
  msg?: string;
  status?: CompanyStatus;
}[];
}

export interface CompanyDashboard {
  recruiting_job_count: number;
  today_apply_count: number;
  pending_apply_count: number;
  pending_interview_count: number;
  unread_message_count?: number;
  package?: {
  name?: string;
  end_at?: string;
  job_post_remain?: number | null;
  job_refresh_remain?: number | null;
  resume_view_remain?: number | null;
} | null;
  todos?: {
  code?: string;
  label?: string;
  count?: number;
  path?: string;
}[];
}

export interface CompanyListResult {
  list: CompanySummary[];
  total?: number;
  page: number;
  page_size: number;
}

export interface AdminCompanyListResult {
  list: AdminCompany[];
  total?: number;
  page: number;
  page_size: number;
  stats?: {
  total?: number;
  active?: number;
  pending_review?: number;
};
}

export type CompanyListEnvelope = Envelope & {
  data?: CompanyListResult;
};

export type AdminCompanyListEnvelope = Envelope & {
  data?: AdminCompanyListResult;
};

export type CompanyDetailEnvelope = Envelope & {
  data?: CompanyDetail;
};

export type CompanyProfileEnvelope = Envelope & {
  data?: CompanyProfile;
};

export type CompanyAuthEnvelope = Envelope & {
  data?: CompanyAuthInfo;
};

export type MemberEnvelope = Envelope & {
  data?: CompanyMember;
};

export type MemberListEnvelope = Envelope & {
  data?: {
  list: CompanyMember[];
  total?: number;
};
};

export type DashboardEnvelope = Envelope & {
  data?: CompanyDashboard;
};

export type AdminCompanyEnvelope = Envelope & {
  data?: AdminCompanyDetail;
};

export type CompanyActionEnvelope = Envelope & ({
  data?: {
  id: number;
  status: CompanyStatus;
  auth_status?: "unsubmitted" | "pending_review" | "approved" | "rejected";
};
});

export type BatchReviewEnvelope = Envelope & {
  data?: BatchReviewResult;
};

// ---- components.yaml ----
export interface Envelope {
  code: number;
  msg: string;
  data?: unknown;
  trace_id: string;
}

export type Error = Envelope & ({
  code?: 40001 | 40101 | 40301 | 40401 | 40901 | 42201 | 42901 | 50001;
  data?: {
  errors?: {
  field: string;
  code: string;
  message: string;
}[];
  retry_after?: number;
  task_id?: string;
} | null;
});

export interface TenantSummary {
  id: number;
  code: string;
  name: string;
}

export interface UserSummary {
  id: number;
  nickname: string;
  avatar_url?: string;
  mobile_masked?: string;
}

export interface CityBrief {
  code: string;
  name: string;
  province_code?: string | null;
  district_code?: string | null;
  district_name?: string | null;
}

export interface IndustryBrief {
  id: number;
  name: string;
}

export interface CategoryBrief {
  id: number;
  name: string;
  parent_id?: number | null;
}

export interface CompanyBrief {
  id: number;
  name: string;
  short_name?: string;
  logo_url?: string;
  industry?: IndustryBrief;
  scale?: string;
  city?: CityBrief;
  verified?: boolean;
}

export type ExperienceLevel = "none" | "under_1" | "one_to_3" | "three_to_5" | "five_to_10" | "over_10";

export type EducationLevel = "none" | "high_school" | "associate" | "bachelor" | "master" | "doctor";

export interface PageMeta {
  page: number;
  page_size: number;
  total: number;
}

// ---- conversations.yaml ----
export interface ConversationPeer {
  type: "user" | "company";
  id: number;
  name: string;
  avatar_url?: string | null;
  subtitle?: string | null;
}

export interface LastMessage {
  type: MessageType;
  preview?: string;
  sent_at: string;
  sender_type?: "self" | "peer" | "system";
}

export interface ConversationSummary {
  id: number;
  peer: ConversationPeer;
  job?: JobRef;
  unreplied?: boolean;
  unread_count: number;
  last_message?: LastMessage;
  assignee?: {
  company_user_id?: number;
  name?: string;
} | null;
  updated_at: string;
}

export type MessageType = "text" | "image" | "file" | "system";

export interface Message {
  id: number;
  conversation_id: number;
  type: MessageType;
  sender_type: "user" | "company" | "system";
  sender?: {
  id?: number;
  name?: string;
  avatar_url?: string | null;
};
  content?: string | null;
  file?: {
  file_id?: number;
  url?: string;
  name?: string;
  size?: number;
} | null;
  client_msg_id?: string | null;
  created_at: string;
}

export interface SendMessageRequest {
  type: "text" | "image" | "file";
  content?: string;
  file_id?: number;
  client_msg_id: string;
}

export interface OpenConversationRequest {
  company_id?: number;
  user_id?: number;
  job_id?: number;
}

export interface ConversationListResult {
  list: ConversationSummary[];
  total?: number;
  page: number;
  page_size: number;
}

export interface MessageListResult {
  list: Message[];
  next_cursor?: string | null;
  has_more?: boolean;
}

export type ConversationListEnvelope = Envelope & {
  data?: ConversationListResult;
};

export type MessageListEnvelope = Envelope & {
  data?: MessageListResult;
};

export type MessageEnvelope = Envelope & {
  data?: Message;
};

export type UnreadEnvelope = Envelope & {
  data?: {
  unread_total: number;
  unread_conversations: number;
};
};

// ---- feedback.yaml ----
export type FeedbackType = "suggestion" | "bug" | "experience" | "other";

export type FeedbackStatus = "pending" | "processing" | "resolved" | "closed";

export interface Feedback {
  id: number;
  type: FeedbackType;
  content: string;
  images?: string[];
  contact?: string | null;
  page_url?: string | null;
  app_version?: string | null;
  device?: string | null;
  status: FeedbackStatus;
  reply?: string | null;
  replied_at?: string | null;
  created_at: string;
}

export type AdminFeedback = Feedback & ({
  user?: UserSummary;
  internal_note?: string | null;
  sla_breached?: boolean;
});

export interface FeedbackCreateRequest {
  type: FeedbackType;
  content: string;
  images?: string[];
  contact?: string;
  page_url?: string;
  app_version?: string;
  device?: string;
}

export interface FeedbackReplyRequest {
  reply: string;
  status?: FeedbackStatus;
  internal_note?: string;
}

export type ComplaintTargetType = "job_post" | "company" | "user" | "article" | "message";

export type ComplaintReason = "fake_job" | "fraud" | "discrimination" | "harassment" | "privacy" | "spam" | "other";

export type ComplaintStatus = "pending" | "processing" | "upheld" | "rejected" | "closed";

export type ComplaintPenalty = "none" | "warning" | "offline_job" | "disable_company" | "ban_user";

export interface Complaint {
  id: number;
  target_type: ComplaintTargetType;
  target_id: string;
  target_title?: string | null;
  reason: ComplaintReason;
  description: string;
  evidence_urls?: string[];
  contact?: string | null;
  anonymous: boolean;
  status: ComplaintStatus;
  result?: "upheld" | "rejected" | null;
  penalty?: ComplaintPenalty | null;
  handled_at?: string | null;
  created_at: string;
}

export type AdminComplaint = Complaint & ({
  submitter?: UserSummary;
  note?: string | null;
  same_target_count?: number;
});

export interface ComplaintCreateRequest {
  target_type: ComplaintTargetType;
  target_id: string;
  reason: ComplaintReason;
  description: string;
  evidence_urls?: string[];
  contact?: string;
  anonymous?: boolean;
}

export interface ComplaintHandleRequest {
  result: "upheld" | "rejected";
  penalty: ComplaintPenalty;
  note: string;
  notify?: boolean;
}

export type FeedbackPageEnvelope = Envelope & {
  data?: {
  list: Feedback[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type FeedbackEnvelope = Envelope & {
  data?: Feedback;
};

export type AdminFeedbackPageEnvelope = Envelope & {
  data?: {
  list: AdminFeedback[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AdminFeedbackEnvelope = Envelope & {
  data?: AdminFeedback;
};

export type ComplaintPageEnvelope = Envelope & {
  data?: {
  list: Complaint[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type ComplaintEnvelope = Envelope & {
  data?: Complaint;
};

export type AdminComplaintPageEnvelope = Envelope & {
  data?: {
  list: AdminComplaint[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AdminComplaintEnvelope = Envelope & {
  data?: AdminComplaint;
};

// ---- files.yaml ----
export type FilePurpose = "avatar" | "company_logo" | "company_image" | "license" | "job_image" | "resume_attachment" | "article_cover" | "banner" | "invoice" | "other";

export type FileScanStatus = "pending" | "clean" | "infected" | "failed";

export interface FileObject {
  id: number;
  url: string;
  name: string;
  size: number;
  mime: string;
  purpose: FilePurpose;
  scan_status: FileScanStatus;
  width?: number | null;
  height?: number | null;
  created_at: string;
}

export interface PresignRequest {
  filename: string;
  size: number;
  mime: string;
  purpose: FilePurpose;
}

export interface PresignResult {
  file_id: number;
  upload_url: string;
  method: string;
  headers: {
  [key: string]: string;
};
  expires_at: string;
}

export type FileEnvelope = Envelope & {
  data?: FileObject;
};

export interface FilePage {
  list: FileObject[];
  total: number;
  page: number;
  page_size: number;
}

export type FilePageEnvelope = Envelope & {
  data?: FilePage;
};

export type PresignEnvelope = Envelope & {
  data?: PresignResult;
};

// ---- home.yaml ----
export interface BannerBrief {
  id: number;
  title?: string | null;
  image_url: string;
  link_type?: "none" | "job" | "company" | "article" | "activity" | "external";
  link_value?: string | null;
  sort?: number;
}

export interface QuickEntry {
  code: string;
  label: string;
  icon_url?: string | null;
  path?: string;
}

export interface ArticleBrief {
  id: number;
  title: string;
  summary?: string | null;
  cover_url?: string | null;
  published_at: string;
}

export interface NoticeBrief {
  id: number;
  title: string;
  published_at: string;
  is_pinned?: boolean;
}

export interface HomeFeed {
  banners: BannerBrief[];
  quick_entries: QuickEntry[];
  categories: CategoryBrief[];
  recommend_jobs: JobPostSummary[];
  latest_articles: ArticleBrief[];
  notices: NoticeBrief[];
  unread_notification_count?: number | null;
  degraded?: string[];
  server_time?: string;
}

export type HomeEnvelope = Envelope & {
  data?: HomeFeed;
};

// ---- interviews.yaml ----
export type InterviewStatus = "pending" | "confirmed" | "completed" | "cancelled" | "no_show";

export type InterviewType = "onsite" | "video" | "phone";

export interface CandidateBrief {
  user_id: number;
  nickname?: string;
  realname?: string | null;
  mobile_masked?: string | null;
}

export interface InterviewSummary {
  id: number;
  application_id: number;
  job: JobRef;
  company?: CompanyBrief;
  candidate?: CandidateBrief;
  round: number;
  type: InterviewType;
  scheduled_at: string;
  duration_minutes: number;
  status: InterviewStatus;
  location?: string | null;
  meeting_url?: string | null;
  confirmed_at?: string | null;
  canceled_reason?: string | null;
}

export type Interview = InterviewSummary & ({
  remark?: string | null;
  feedback?: string | null;
  created_at?: string;
  updated_at?: string;
});

export interface InterviewCreateRequest {
  application_id: number;
  round: number;
  type: InterviewType;
  scheduled_at: string;
  duration_minutes: number;
  location?: string;
  meeting_url?: string;
  remark?: string;
}

export interface InterviewUpdateRequest {
  type?: InterviewType;
  scheduled_at?: string;
  duration_minutes?: number;
  location?: string;
  meeting_url?: string;
  remark?: string;
}

export interface InterviewListResult {
  list: InterviewSummary[];
  total?: number;
  page: number;
  page_size: number;
  stats?: {
  pending?: number;
  confirmed?: number;
  completed?: number;
  cancelled?: number;
};
}

export type InterviewListEnvelope = Envelope & {
  data?: InterviewListResult;
};

export type InterviewEnvelope = Envelope & {
  data?: Interview;
};

export type InterviewActionEnvelope = Envelope & {
  data?: {
  id: number;
  status: InterviewStatus;
  scheduled_at?: string;
};
};

// ---- job-fairs.yaml ----
export type JobFairType = "online" | "offline" | "hybrid";

export type JobFairStatus = "draft" | "published" | "ended" | "cancelled";

export interface JobFairSummary {
  id: number;
  title: string;
  type: JobFairType;
  city?: string | null;
  venue?: string | null;
  start_at: string;
  end_at: string;
  signup_deadline?: string | null;
  cover_url?: string | null;
  company_count?: number;
  job_count?: number;
  status: JobFairStatus;
}

export type JobFair = JobFairSummary & ({
  description: string;
  capacity?: number | null;
  signup_count: number;
  created_at: string;
  updated_at: string;
});

export type JobFairSignupStatus = "pending" | "confirmed" | "checked_in" | "cancelled" | "rejected";

export interface JobFairSignup {
  id: number;
  fair_id: number;
  user?: UserSummary;
  name: string;
  phone: string;
  resume_id?: number | null;
  status: JobFairSignupStatus;
  source: "user" | "admin";
  created_at: string;
}

export type JobFairDetail = JobFair & ({
  my_signup?: JobFairSignup | null;
});

export interface JobFairUpsertRequest {
  title?: string;
  type?: JobFairType;
  city?: string;
  venue?: string;
  start_at?: string;
  end_at?: string;
  signup_deadline?: string | null;
  capacity?: number | null;
  cover_url?: string;
  description?: string;
  status?: JobFairStatus;
}

export interface JobFairSignupRequest {
  name: string;
  phone: string;
  resume_id?: number;
}

export type JobFairPageEnvelope = Envelope & {
  data?: {
  list: JobFairSummary[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type JobFairDetailEnvelope = Envelope & {
  data?: JobFairDetail;
};

export type JobFairEnvelope = Envelope & {
  data?: JobFair;
};

export type JobFairSignupEnvelope = Envelope & {
  data?: JobFairSignup;
};

export type JobFairSignupPageEnvelope = Envelope & {
  data?: {
  list: JobFairSignup[];
  total?: number;
  page: number;
  page_size: number;
};
};

// ---- job-posts.yaml ----
export type JobPostStatus = "draft" | "pending_review" | "published" | "rejected" | "offline" | "closed" | "expired";

export type EmploymentType = "full_time" | "part_time" | "internship";

export interface SalaryRange {
  min_cent: number;
  max_cent: number;
  months: number;
  negotiable: boolean;
}

export interface JobPostSummary {
  id: number;
  title: string;
  company: CompanyBrief;
  category?: CategoryBrief;
  city: CityBrief;
  employment_type: EmploymentType;
  salary: SalaryRange;
  experience_level?: ExperienceLevel;
  education_level?: EducationLevel;
  headcount?: number;
  status: JobPostStatus;
  is_top?: boolean;
  published_at?: string | null;
  refreshed_at?: string;
  expires_at?: string | null;
  view_count?: number;
  application_count?: number;
}

export type JobPost = JobPostSummary & ({
  address?: string;
  longitude?: number | null;
  latitude?: number | null;
  description: string;
  requirement: string;
  benefit_tags?: string[];
  publisher?: {
  id?: number;
  name?: string;
  mobile_masked?: string;
};
  audit?: JobPostAuditRecord;
  created_at: string;
  updated_at: string;
});

export interface JobPostDetail {
  job: JobPostSummary;
  description?: string;
  requirement?: string;
  benefit_tags?: string[];
  company: CompanyBrief;
  company_job_count?: number;
  is_favorite?: boolean | null;
  application_status?: "submitted" | "viewed" | "communicating" | "interviewing" | "offered" | "rejected" | "withdrawn" | null;
  similar_job_ids?: number[];
}

export interface JobPostAuditRecord {
  status?: "pending_review" | "published" | "rejected" | "offline";
  remark?: string | null;
  reviewer_name?: string | null;
  reviewed_at?: string | null;
}

export interface JobPostCreateRequest {
  title: string;
  category_id: number;
  employment_type: EmploymentType;
  experience_level?: ExperienceLevel;
  education_level?: EducationLevel;
  salary: SalaryRange;
  headcount?: number;
  city_code: string;
  district_code?: string;
  address?: string;
  longitude?: number;
  latitude?: number;
  description: string;
  requirement: string;
  benefit_tags?: string[];
  submit?: boolean;
}

export interface JobPostUpdateRequest {
  title?: string;
  category_id?: number;
  employment_type?: EmploymentType;
  experience_level?: ExperienceLevel;
  education_level?: EducationLevel;
  salary?: SalaryRange;
  headcount?: number;
  city_code?: string;
  district_code?: string;
  address?: string;
  longitude?: number;
  latitude?: number;
  description?: string;
  requirement?: string;
  benefit_tags?: string[];
  expires_at?: string;
}

export interface JobPostReviewRequest {
  remark?: string;
}

export interface JobPostBatchReviewRequest {
  action: "approve" | "reject";
  job_ids: number[];
  remark?: string;
}

export interface JobPostBatchReviewResult {
  succeeded: number;
  failed: number;
  results: {
  job_id: number;
  ok: boolean;
  code?: number;
  msg?: string;
  status?: JobPostStatus;
}[];
}

export interface JobPostListResult {
  list: JobPostSummary[];
  total?: number;
  page: number;
  page_size: number;
  stats?: {
  pending_review?: number;
  published?: number;
  rejected?: number;
};
}

export interface JobPostActionResult {
  id: number;
  status: JobPostStatus;
  refreshed_at?: string | null;
}

export type JobPostEnvelope = Envelope & {
  data?: JobPost;
};

export type JobPostListEnvelope = Envelope & {
  data?: JobPostListResult;
};

export type JobPostDetailEnvelope = Envelope & {
  data?: JobPostDetail;
};

export type JobPostActionEnvelope = Envelope & {
  data?: JobPostActionResult;
};

export type JobPostsBatchReviewEnvelope = Envelope & {
  data?: JobPostBatchReviewResult;
};

// ---- job-seekers.yaml ----
export interface JobSeeker {
  id?: number;
  mobile?: string;
  nickname?: string;
  avatar?: string;
  gender?: string;
  status?: "active" | "disabled";
  email?: string;
  last_login_at?: string;
  created_at?: string;
  resume_id?: number;
  resume_name?: string;
  education_level?: string;
  work_years?: number;
  job_status?: string;
  expect_city_code?: string;
  resume_status?: string;
  resume_updated_at?: string;
}

export interface JobSeekerPage {
  list?: JobSeeker[];
  total?: number;
  page?: number;
  page_size?: number;
  counts?: JobSeekerCounts;
}

export interface JobSeekerCounts {
  total?: number;
  active?: number;
  disabled?: number;
  with_resume?: number;
}

export type JobSeekerDetail = JobSeeker & {
  resume_count?: number;
};

export interface SetStatusRequest {
  status: "active" | "disabled";
  reason?: string;
}

export interface UpdateRequest {
  nickname?: string;
  mobile?: string;
  email?: string | null;
}

// ---- moderation.yaml ----
export type ModerationTargetType = "job_post" | "company" | "article" | "resume" | "message" | "comment";

export type ModerationStatus = "pending" | "approved" | "rejected";

export interface ModerationSubmitter {
  id: number;
  name: string;
  type: "user" | "company";
}

export interface ModerationRecord {
  id: number;
  target_type: ModerationTargetType;
  target_id: string;
  target_title?: string | null;
  priority?: "low" | "normal" | "high";
  status: ModerationStatus;
  submitter?: ModerationSubmitter;
  snapshot?: {
  [key: string]: unknown;
};
  reason?: string | null;
  note?: string | null;
  reviewer?: UserSummary | null;
  reviewed_at?: string | null;
  created_at: string;
}

export interface ModerationRejectRequest {
  reason: string;
  penalty?: "none" | "warning" | "offline_job" | "disable_company" | "ban_user";
  note?: string;
}

export type SensitiveCategory = "politics" | "porn" | "violence" | "fraud" | "ad" | "other";

export type SensitiveLevel = "block" | "review";

export interface SensitiveWord {
  id: number;
  keyword: string;
  category: SensitiveCategory;
  level: SensitiveLevel;
  enabled: boolean;
  hit_count?: number;
  created_at?: string;
  updated_at?: string;
}

export interface SensitiveWordCreateRequest {
  keyword: string;
  category: SensitiveCategory;
  level: SensitiveLevel;
  enabled?: boolean;
}

export interface SensitiveWordUpdateRequest {
  keyword?: string;
  category?: SensitiveCategory;
  level?: SensitiveLevel;
  enabled?: boolean;
}

export interface SensitiveWordImportRequest {
  mode?: "merge" | "skip";
  text?: string;
  items?: {
  keyword: string;
  category?: SensitiveCategory;
  level?: SensitiveLevel;
}[];
  category?: SensitiveCategory;
  level?: SensitiveLevel;
}

export interface SensitiveWordImportResult {
  created: number;
  updated: number;
  skipped: number;
  invalid?: string[];
}

export interface SensitiveMatch {
  keyword: string;
  category: SensitiveCategory;
  level: SensitiveLevel;
  positions?: number[];
}

export interface SensitiveTestResult {
  action: "pass" | "review" | "block";
  matches: SensitiveMatch[];
}

export type ModerationQueueEnvelope = Envelope & {
  data?: {
  list: ModerationRecord[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type ModerationRecordPageEnvelope = Envelope & {
  data?: {
  list: ModerationRecord[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type ModerationRecordEnvelope = Envelope & {
  data?: ModerationRecord;
};

export type SensitiveWordPageEnvelope = Envelope & {
  data?: {
  list: SensitiveWord[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type SensitiveWordEnvelope = Envelope & {
  data?: SensitiveWord;
};

export type SensitiveWordImportEnvelope = Envelope & {
  data?: SensitiveWordImportResult;
};

export type SensitiveWordTestEnvelope = Envelope & {
  data?: SensitiveTestResult;
};

// ---- notifications.yaml ----
export type NotificationType = "application" | "interview" | "audit" | "order" | "quota" | "announcement" | "system";

export type NotificationChannel = "inapp" | "sms" | "email" | "wechat_subscribe";

export interface NotificationLink {
  type: "job" | "company" | "application" | "interview" | "article" | "activity" | "order" | "url";
  value: string;
}

export interface Notification {
  id: number;
  type: NotificationType;
  title: string;
  content?: string;
  is_read: boolean;
  read_at?: string | null;
  link?: NotificationLink;
  created_at: string;
}

export interface NotificationListResult {
  list: Notification[];
  total?: number;
  page: number;
  page_size: number;
}

export interface NotificationAudience {
  type: "all_users" | "all_companies" | "users" | "companies";
  ids?: number[];
}

export interface NotificationSendRequest {
  audience: NotificationAudience;
  channels: NotificationChannel[];
  type: NotificationType;
  title: string;
  content: string;
  link?: NotificationLink;
  scheduled_at?: string | null;
}

export interface Broadcast {
  id: number;
  title: string;
  content?: string | null;
  target_type: number;
  status: "draft" | "published";
  published_at?: string | null;
  created_at: string;
}

export type NotificationListEnvelope = Envelope & {
  data?: NotificationListResult;
};

export type NotificationEnvelope = Envelope & {
  data?: Notification;
};

export type NotificationsUnreadEnvelope = Envelope & {
  data?: {
  unread_total: number;
  by_type?: {
  [key: string]: number;
};
};
};

export type BroadcastEnvelope = Envelope & {
  data?: Broadcast;
};

export type BroadcastListEnvelope = Envelope & {
  data?: {
  list: Broadcast[];
  total: number;
};
};

export interface NotificationTemplate {
  code: string;
  name?: string;
  channel: NotificationChannel;
  scene?: string;
  title: string;
  body: string;
  variables: string[];
  enabled: boolean;
  updated_at: string;
  updated_by?: number | null;
}

export interface NotificationTemplateUpdateRequest {
  title: string;
  body: string;
  enabled: boolean;
}

export type NotificationTemplateEnvelope = Envelope & {
  data?: NotificationTemplate;
};

export type NotificationTemplateListEnvelope = Envelope & {
  data?: {
  list: NotificationTemplate[];
};
};

export type AnnouncementTargetType = 1 | 2 | 3;

export type AnnouncementStatus = "draft" | "published";

export interface Announcement {
  id: number;
  title: string;
  content?: string | null;
  target_type: AnnouncementTargetType;
  status: AnnouncementStatus;
  is_pinned: boolean;
  published_at?: string | null;
  created_at: string;
  updated_at: string;
}

export interface AnnouncementCreateRequest {
  title: string;
  content?: string | null;
  target_type: AnnouncementTargetType;
  status?: AnnouncementStatus;
  is_pinned?: boolean;
}

export interface AnnouncementUpdateRequest {
  title: string;
  content?: string | null;
  target_type: AnnouncementTargetType;
  is_pinned: boolean;
}

export interface AnnouncementPublishRequest {
  action: "publish" | "offline";
}

export type AnnouncementEnvelope = Envelope & {
  data?: Announcement;
};

export type AnnouncementPageEnvelope = Envelope & {
  data?: {
  list: Announcement[];
  total: number;
  page: number;
  page_size: number;
};
};

// ---- orders.yaml ----
export type OrderType = "package" | "boost";

export type OrderStatus = "pending_payment" | "paid" | "cancelled" | "expired" | "refunding" | "refunded";

export type PayChannel = "wechat_jsapi" | "wechat_native" | "wechat_h5" | "alipay_page" | "alipay_wap";

export type OrderChannel = "wechat_jsapi" | "wechat_native" | "wechat_h5" | "alipay_page" | "alipay_wap" | "offline";

export type InvoiceType = "personal" | "company";

export type InvoiceStatus = "pending" | "issuing" | "issued" | "rejected" | "cancelled";

export interface PackageQuota {
  job_post_limit?: number | null;
  resume_view_limit?: number | null;
  boost_count?: number | null;
  member_limit?: number | null;
}

export interface Package {
  id: number;
  code: string;
  name: string;
  description?: string | null;
  duration_days: number;
  price_cent: number;
  original_price_cent?: number | null;
  quota?: PackageQuota;
  features?: string[];
  recommended?: boolean;
}

export interface QuotaUsage {
  limit?: number | null;
  used: number;
  remaining?: number | null;
}

export interface Subscription {
  id: number;
  package_id: number;
  package_name: string;
  status: "active" | "expired" | "cancelled";
  start_at: string;
  end_at: string;
  auto_renew?: boolean;
  days_left?: number;
  quota: {
  job_post?: QuotaUsage;
  resume_view?: QuotaUsage;
  boost?: QuotaUsage;
  member?: QuotaUsage;
};
}

export interface AdminSubscription {
  id: number;
  company_id: number;
  company_name?: string;
  package_id: number;
  package_name: string;
  status: "active" | "expired" | "cancelled";
  start_at: string;
  end_at: string;
  days_left?: number;
  quota: {
  job_post?: QuotaUsage;
  resume_view?: QuotaUsage;
  boost?: QuotaUsage;
  member?: QuotaUsage;
};
}

export interface OrderBoostInfo {
  job_post_id: number;
  job_title?: string | null;
  days: number;
}

export interface OrderPackageInfo {
  package_id: number;
  name: string;
  duration_days: number;
}

export interface Order {
  id: number;
  order_no: string;
  type: OrderType;
  status: OrderStatus;
  title: string;
  amount_cent: number;
  discount_cent?: number;
  payable_cent: number;
  paid_cent?: number | null;
  channel?: OrderChannel | null;
  package?: OrderPackageInfo | null;
  boost?: OrderBoostInfo | null;
  company_id?: number;
  company_name?: string | null;
  expires_at?: string | null;
  paid_at?: string | null;
  refund_amount_cent?: number | null;
  refunded_at?: string | null;
  created_at: string;
  updated_at: string;
}

export interface OrderCreateRequest {
  type: OrderType;
  package_id?: number;
  job_post_id?: number;
  boost_days?: 7 | 15 | 30;
}

export interface AdminPackageOrderRequest {
  package_id: number;
  remark?: string | null;
}

export interface AdminPackageOrderResult {
  order: Order;
  subscription: AdminSubscription;
}

export type AdminPackageOrderResultEnvelope = Envelope & {
  data?: AdminPackageOrderResult;
};

export interface PayParams {
  channel: PayChannel;
  payload: {
  [key: string]: string;
};
  expires_at: string;
}

export interface Invoice {
  id: number;
  company_id?: number;
  company_name?: string | null;
  order_ids: number[];
  amount_cent: number;
  type: InvoiceType;
  title: string;
  tax_no?: string | null;
  email?: string;
  status: InvoiceStatus;
  invoice_no?: string | null;
  file_url?: string | null;
  reject_reason?: string | null;
  remark?: string | null;
  issued_at?: string | null;
  created_at: string;
}

export interface InvoiceCreateRequest {
  order_ids: number[];
  type: InvoiceType;
  title: string;
  tax_no?: string;
  email: string;
  remark?: string;
}

export type OrderPageEnvelope = Envelope & {
  data?: {
  list: Order[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type OrderEnvelope = Envelope & {
  data?: Order;
};

export type OrderActionEnvelope = Envelope & ({
  data?: {
  id: number;
  status: OrderStatus;
  refund_amount_cent?: number | null;
};
});

export type PackageListEnvelope = Envelope & {
  data?: {
  list: Package[];
};
};

export type SubscriptionEnvelope = Envelope & ({
  data?: Subscription | null;
});

export type AdminSubscriptionPageEnvelope = Envelope & {
  data?: {
  list: AdminSubscription[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AdminSubscriptionActionEnvelope = Envelope & ({
  data?: {
  id: number;
  status: "active" | "expired" | "cancelled";
};
});

export type AdminPackageListEnvelope = Envelope & {
  data?: {
  list: Package[];
};
};

export type PayParamsEnvelope = Envelope & {
  data?: PayParams;
};

export type InvoicePageEnvelope = Envelope & {
  data?: {
  list: Invoice[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type InvoiceEnvelope = Envelope & {
  data?: Invoice;
};

// ---- platform.yaml ----
export type TenantStatus = "provisioning" | "active" | "grace" | "frozen" | "disabled" | "archived";

export interface Tenant {
  id: number;
  code: string;
  name: string;
  status: TenantStatus;
  contact_name?: string | null;
  contact_phone?: string | null;
  remark?: string | null;
  package_id?: number | null;
  package_name?: string | null;
  subscription_status?: "active" | "expired" | "cancelled" | null;
  subscription_end_at?: string | null;
  primary_domain?: string | null;
  domain_count?: number;
  admin_count?: number;
  company_count?: number;
  user_count?: number;
  disabled_reason?: string | null;
  created_at: string;
  updated_at: string;
}

export interface TenantCreateRequest {
  name: string;
  code: string;
  contact_name?: string;
  contact_phone?: string;
  admin_name: string;
  admin_phone: string;
  admin_password?: string;
  package_id?: number;
}

export interface TenantUpdateRequest {
  name?: string;
  contact_name?: string | null;
  contact_phone?: string | null;
  remark?: string | null;
}

export interface TenantInitialAdmin {
  username: string;
  phone: string;
  initial_password?: string | null;
}

export type TenantCreateResult = Tenant & {
  default_host: string;
  initial_admin?: TenantInitialAdmin;
};

export type DomainStatus = "pending" | "verified" | "failed";

export interface DnsRecord {
  type: "TXT" | "CNAME";
  name: string;
  value: string;
}

export interface Domain {
  id: number;
  tenant_id: number;
  host: string;
  type: "custom" | "subdomain";
  status: DomainStatus;
  is_primary: boolean;
  dns_record?: DnsRecord | null;
  last_error?: string | null;
  verified_at?: string | null;
  last_checked_at?: string | null;
  created_at?: string;
}

export interface DomainCreateRequest {
  host: string;
  is_primary?: boolean;
}

export type PackageStatus = "enabled" | "disabled";

export interface PackageTemplate {
  id: number;
  code: string;
  name: string;
  description?: string | null;
  duration_days: number;
  price_cent: number;
  original_price_cent?: number | null;
  quota?: PackageQuota;
  features?: string[];
  recommended?: boolean;
  status: PackageStatus;
  tenant_count?: number;
  sort?: number;
  created_at?: string;
  updated_at?: string;
}

export interface PackageUpsertRequest {
  code?: string;
  name?: string;
  description?: string | null;
  duration_days?: number;
  price_cent?: number;
  original_price_cent?: number | null;
  quota?: PackageQuota;
  features?: string[];
  recommended?: boolean;
  sort?: number;
  status?: PackageStatus;
}

export type QuotaResource = "job_post" | "resume_view" | "boost" | "member" | "storage_mb";

export interface PlatformQuotaItem {
  resource: QuotaResource;
  limit?: number | null;
  used: number;
  remaining?: number | null;
  reset_at?: string | null;
}

export interface QuotaUpdateRequest {
  mode: "override" | "add";
  items: {
  resource: QuotaResource;
  limit: number;
}[];
  reason?: string;
}

export interface PlatformSubscription {
  id: number;
  tenant_id: number;
  tenant_name?: string;
  package_id: number;
  package_name: string;
  status: "active" | "expired" | "cancelled";
  source?: "purchase" | "grant" | "system";
  start_at: string;
  end_at: string;
  duration_days?: number;
  amount_cent?: number | null;
  remark?: string | null;
  created_at?: string;
}

export interface SubscriptionGrantRequest {
  package_id: number;
  duration_days?: number;
  start_at?: string | null;
  remark?: string;
}

export interface WechatAccountConfig {
  app_id?: string | null;
  app_secret_masked?: string | null;
  verified_at?: string | null;
  unionid_ready?: boolean;
  last_error?: string | null;
}

export interface WechatConfig {
  tenant_id: number;
  official_account?: WechatAccountConfig | null;
  mini_program?: WechatAccountConfig | null;
  updated_at: string;
}

export interface WechatConfigUpdateRequest {
  official_account?: {
  app_id?: string;
  app_secret?: string;
};
  mini_program?: {
  app_id?: string;
  app_secret?: string;
};
}

export interface WechatVerifyItem {
  ok?: boolean;
  unionid_ready?: boolean;
  error?: string | null;
}

export interface WechatVerifyResult {
  official_account: WechatVerifyItem;
  mini_program: WechatVerifyItem;
}

export type ImpersonationStatus = "issued" | "used" | "revoked" | "expired";

export interface Impersonation {
  id: number;
  tenant_id: number;
  tenant_name: string;
  operator?: UserSummary;
  target: "admin" | "company";
  status: ImpersonationStatus;
  reason: string;
  expires_at: string;
  used_at?: string | null;
  created_at: string;
}

export type ImpersonationCreateResult = Impersonation & {
  ticket: string;
  login_url: string;
};

export interface PlatformAuditLog {
  id: number;
  operator?: UserSummary;
  action: string;
  target_type: string;
  target_id?: string | null;
  detail?: {
  [key: string]: unknown;
};
  ip?: string | null;
  user_agent?: string | null;
  created_at: string;
}

export interface PlatformMenuItem {
  id: number;
  name: string;
  path: string;
  icon?: string | null;
  sort: number;
  permission?: string | null;
  children: PlatformMenuItem[];
}

export type PlatformMenuListEnvelope = Envelope & {
  data?: {
  list: PlatformMenuItem[];
};
};

export type TenantPageEnvelope = Envelope & {
  data?: {
  list: Tenant[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type TenantEnvelope = Envelope & {
  data?: Tenant;
};

export type TenantCreateEnvelope = Envelope & {
  data?: TenantCreateResult;
};

export type TenantActionEnvelope = Envelope & {
  data?: {
  id: number;
  status: TenantStatus;
};
};

export type DomainListEnvelope = Envelope & {
  data?: {
  list: Domain[];
};
};

export type DomainEnvelope = Envelope & {
  data?: Domain;
};

export type PackagePageEnvelope = Envelope & {
  data?: {
  list: PackageTemplate[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type PackageEnvelope = Envelope & {
  data?: PackageTemplate;
};

export type QuotaListEnvelope = Envelope & {
  data?: {
  list: PlatformQuotaItem[];
};
};

export type SubscriptionPageEnvelope = Envelope & {
  data?: {
  list: PlatformSubscription[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type PlatformSubscriptionEnvelope = Envelope & {
  data?: PlatformSubscription;
};

export type SubscriptionActionEnvelope = Envelope & ({
  data?: {
  id: number;
  status: "active" | "expired" | "cancelled";
  ended_at?: string | null;
};
});

export type WechatConfigEnvelope = Envelope & {
  data?: WechatConfig;
};

export type WechatVerifyEnvelope = Envelope & {
  data?: WechatVerifyResult;
};

export type ImpersonationEnvelope = Envelope & {
  data?: ImpersonationCreateResult;
};

export type ImpersonationPageEnvelope = Envelope & {
  data?: {
  list: Impersonation[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type AuditLogPageEnvelope = Envelope & {
  data?: {
  list: PlatformAuditLog[];
  total?: number;
  page: number;
  page_size: number;
};
};

// ---- resumes.yaml ----
export type ResumeStatus = "active" | "blocked";

export type Gender = "male" | "female" | "undisclosed";

export type ResumesJobStatus = "looking" | "open" | "not_looking";

export interface ResumeExpectation {
  category_id?: number | null;
  city_code?: string | null;
  salary_min_cent?: number | null;
  salary_max_cent?: number | null;
  job_status?: ResumesJobStatus;
}

export interface ResumeEducation {
  id?: number;
  school: string;
  major?: string | null;
  degree: EducationLevel;
  start_on?: string | null;
  end_on?: string | null;
  is_full_time?: boolean;
}

export interface ResumeWork {
  id?: number;
  company_name: string;
  position: string;
  start_on?: string | null;
  end_on?: string | null;
  is_current?: boolean;
  description?: string | null;
}

export interface ResumeProject {
  id?: number;
  name: string;
  role?: string | null;
  start_on?: string | null;
  end_on?: string | null;
  description?: string | null;
  link_url?: string | null;
}

export interface ResumeAttachment {
  id: number;
  file_id: number;
  name: string;
  url: string;
  size?: number;
  created_at?: string;
}

export interface ResumeSummary {
  id: number;
  title: string;
  status: ResumeStatus;
  is_public: boolean;
  is_default: boolean;
  name?: string;
  gender?: Gender;
  age?: number | null;
  work_years?: number | null;
  education_level?: EducationLevel;
  current_city?: CityBrief;
  expect?: ResumeExpectation;
  is_top?: boolean;
  top_expire_at?: string | null;
  updated_at?: string;
}

export type Resume = ResumeSummary & ({
  mobile?: string | null;
  email?: string | null;
  birth_year?: number | null;
  job_status?: ResumesJobStatus;
  self_intro?: string | null;
  educations?: ResumeEducation[];
  works?: ResumeWork[];
  projects?: ResumeProject[];
  attachments?: ResumeAttachment[];
  created_at?: string;
});

export interface ResumeUpsertRequest {
  title: string;
  name: string;
  gender?: Gender;
  birth_year?: number;
  mobile?: string;
  email?: string;
  current_city_code?: string;
  work_years: number;
  education_level: EducationLevel;
  job_status?: ResumesJobStatus;
  self_intro?: string;
  is_public?: boolean;
  expect?: ResumeExpectation;
  educations?: ResumeEducation[];
  works?: ResumeWork[];
  projects?: ResumeProject[];
}

export interface TalentSummary {
  id: number;
  title: string;
  is_public: boolean;
  name_masked?: string;
  gender?: Gender;
  age?: number | null;
  work_years?: number | null;
  education_level?: EducationLevel;
  current_city?: CityBrief;
  expect?: ResumeExpectation;
  job_status?: ResumesJobStatus;
  is_top?: boolean;
  updated_at?: string;
}

export type Talent = TalentSummary & ({
  name?: string;
  mobile?: string | null;
  email?: string | null;
  self_intro?: string | null;
  educations?: ResumeEducation[];
  works?: ResumeWork[];
  projects?: ResumeProject[];
  attachments?: ResumeAttachment[];
  quota?: {
  charged?: boolean;
  remain?: number | null;
};
});

export interface ResumeListResult {
  list: ResumeSummary[];
  total?: number;
  page: number;
  page_size: number;
}

export interface TalentListResult {
  list: TalentSummary[];
  total?: number;
  page: number;
  page_size: number;
  quota?: {
  remain?: number | null;
  total?: number | null;
};
}

export type ResumeListEnvelope = Envelope & {
  data?: ResumeListResult;
};

export type ResumeEnvelope = Envelope & {
  data?: Resume;
};

export type TalentListEnvelope = Envelope & {
  data?: TalentListResult;
};

export type TalentEnvelope = Envelope & {
  data?: Talent;
};

// ---- system.yaml ----
export interface AdminDashboardCounts {
  pending_job_posts: number;
  pending_companies: number;
  pending_complaints: number;
  open_feedback?: number;
  applications_today: number;
  active_job_posts: number;
  active_companies: number;
  expiring_subscriptions?: number;
}

export interface AdminDashboardTodo {
  type: "job_review" | "company_review" | "complaint" | "feedback";
  title: string;
  count: number;
  path: string;
  priority?: "high" | "normal";
}

export interface TrendPoint {
  date: string;
  count: number;
}

export interface AdminDashboard {
  days: 7 | 30 | 90;
  counts: AdminDashboardCounts;
  todos: AdminDashboardTodo[];
  applications_trend: TrendPoint[];
  new_companies_trend: TrendPoint[];
  generated_at: string;
}

export interface TenantAuditLog {
  id: number;
  operator?: UserSummary;
  action: string;
  target_type: string;
  target_id?: string | null;
  detail?: {
  [key: string]: unknown;
};
  ip?: string | null;
  user_agent?: string | null;
  created_at: string;
}

export type TaskStatus = "pending" | "running" | "succeeded" | "failed";

export interface AsyncTask {
  id: string;
  type: string;
  status: TaskStatus;
  progress: number;
  result_url?: string | null;
  error?: string | null;
  retryable?: boolean;
  created_at: string;
  started_at?: string | null;
  finished_at?: string | null;
}

export interface AppFeatures {
  live?: boolean;
  red_packet?: boolean;
  distribution?: boolean;
  job_fair?: boolean;
}

export interface AppAgreementRef {
  code: string;
  title: string;
  version: number;
}

export interface AppConfig {
  app_name: string;
  company_name: string;
  icp_no?: string | null;
  customer_service_phone?: string | null;
  customer_service_wechat?: string | null;
  work_time?: string | null;
  download?: {
  ios_url?: string | null;
  android_url?: string | null;
};
  share?: {
  title?: string | null;
  description?: string | null;
  url?: string | null;
};
  features: AppFeatures;
  agreements: AppAgreementRef[];
  updated_at: string;
}

export type AdminDashboardEnvelope = Envelope & {
  data?: AdminDashboard;
};

export type SystemAuditLogPageEnvelope = Envelope & {
  data?: {
  list: TenantAuditLog[];
  total?: number;
  page: number;
  page_size: number;
};
};

export type TaskEnvelope = Envelope & {
  data?: AsyncTask;
};

export type AppConfigEnvelope = Envelope & {
  data?: AppConfig;
};

export interface TenantSiteSettings {
  name?: string;
  logo_url?: string | null;
  favicon_url?: string | null;
  seo_title?: string | null;
  seo_keywords?: string | null;
  seo_description?: string | null;
}

export interface TenantContactSettings {
  service_phone?: string | null;
  service_wechat?: string | null;
  service_email?: string | null;
  work_time?: string | null;
  address?: string | null;
  longitude?: number | null;
  latitude?: number | null;
}

export interface TenantRecruitSettings {
  job_review_required?: boolean;
  job_expire_days?: number;
  resume_visibility_default?: "public" | "applied_only" | "hidden";
  allow_anonymous_apply?: boolean;
  max_job_posts_per_company?: number | null;
}

export interface TenantNotifySettings {
  sms_enabled?: boolean;
  email_enabled?: boolean;
  wechat_subscribe_enabled?: boolean;
  daily_sms_limit?: number | null;
}

export interface TenantSettings {
  site: TenantSiteSettings;
  contact: TenantContactSettings;
  recruit: TenantRecruitSettings;
  notify: TenantNotifySettings;
  updated_at: string;
  updated_by?: UserSummary;
}

export interface TenantSettingsUpdateRequest {
  site?: TenantSiteSettings;
  contact?: TenantContactSettings;
  recruit?: TenantRecruitSettings;
  notify?: TenantNotifySettings;
}

export type TenantSettingsEnvelope = Envelope & {
  data?: TenantSettings;
};
