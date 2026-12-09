// 由 tools/sdk/gen_ts.py 生成，请勿手改。
import type { Client } from './client';
import type { AdminPackageOrderRequest, AdminPackageOrderResult, AdminSubscription, Invoice, InvoiceCreateRequest, InvoiceStatus, Order, OrderCreateRequest, OrderStatus, OrderType, Package, PayChannel, PayParams, Subscription } from './types';

export interface CompanyListPackagesArgs {
  query?: {
    include_quota?: boolean;
  };
}

export function companyListPackages(client: Client, args: CompanyListPackagesArgs = {}): Promise<{
  list: Package[];
}> {
  return client.request("GET", `/company/v1/packages`, { query: args.query });
}

export function companyGetSubscription(client: Client): Promise<Subscription | null> {
  return client.request("GET", `/company/v1/subscriptions/current`);
}

export interface CompanyListOrdersArgs {
  query?: {
    type?: OrderType;
    status?: string;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function companyListOrders(client: Client, args: CompanyListOrdersArgs = {}): Promise<{
  list: Order[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/company/v1/orders`, { query: args.query });
}

export interface CompanyCreateOrderArgs {
  headers?: Record<string, string>;
  body: OrderCreateRequest;
}

export function companyCreateOrder(client: Client, args: CompanyCreateOrderArgs): Promise<Order> {
  return client.request("POST", `/company/v1/orders`, { headers: args.headers, body: args.body });
}

export interface CompanyGetOrderArgs {
  id: number;
}

export function companyGetOrder(client: Client, args: CompanyGetOrderArgs): Promise<Order> {
  return client.request("GET", `/company/v1/orders/${args.id}`);
}

export interface CompanyPayOrderArgs {
  id: number;
  headers?: Record<string, string>;
  body: {
  channel: PayChannel;
  return_url?: string;
};
}

export function companyPayOrder(client: Client, args: CompanyPayOrderArgs): Promise<PayParams> {
  return client.request("POST", `/company/v1/orders/${args.id}/pay`, { headers: args.headers, body: args.body });
}

export interface CompanyCancelOrderArgs {
  id: number;
}

export function companyCancelOrder(client: Client, args: CompanyCancelOrderArgs): Promise<{
  id: number;
  status: OrderStatus;
  refund_amount_cent?: number | null;
}> {
  return client.request("POST", `/company/v1/orders/${args.id}/cancel`);
}

export interface CompanySyncOrderPaymentArgs {
  id: number;
}

export function companySyncOrderPayment(client: Client, args: CompanySyncOrderPaymentArgs): Promise<Order> {
  return client.request("POST", `/company/v1/orders/${args.id}/sync-payment`);
}

export interface CompanyListInvoicesArgs {
  query?: {
    status?: InvoiceStatus;
    page?: number;
    page_size?: number;
  };
}

export function companyListInvoices(client: Client, args: CompanyListInvoicesArgs = {}): Promise<{
  list: Invoice[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/company/v1/invoices`, { query: args.query });
}

export interface CompanyCreateInvoiceArgs {
  headers?: Record<string, string>;
  body: InvoiceCreateRequest;
}

export function companyCreateInvoice(client: Client, args: CompanyCreateInvoiceArgs): Promise<Invoice> {
  return client.request("POST", `/company/v1/invoices`, { headers: args.headers, body: args.body });
}

export interface CompanyGetInvoiceArgs {
  id: number;
}

export function companyGetInvoice(client: Client, args: CompanyGetInvoiceArgs): Promise<Invoice> {
  return client.request("GET", `/company/v1/invoices/${args.id}`);
}

export interface AdminListOrdersArgs {
  query?: {
    company_id?: number;
    type?: OrderType;
    status?: OrderStatus;
    keyword?: string;
    created_from?: string;
    created_to?: string;
    page?: number;
    page_size?: number;
  };
}

export function adminListOrders(client: Client, args: AdminListOrdersArgs = {}): Promise<{
  list: Order[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/orders`, { query: args.query });
}

export interface AdminGetOrderArgs {
  id: number;
}

export function adminGetOrder(client: Client, args: AdminGetOrderArgs): Promise<Order> {
  return client.request("GET", `/admin/v1/orders/${args.id}`);
}

export interface AdminRefundOrderArgs {
  id: number;
  headers?: Record<string, string>;
  body: {
  amount_cent: number;
  reason: string;
};
}

export function adminRefundOrder(client: Client, args: AdminRefundOrderArgs): Promise<{
  id: number;
  status: OrderStatus;
  refund_amount_cent?: number | null;
}> {
  return client.request("POST", `/admin/v1/orders/${args.id}/refund`, { headers: args.headers, body: args.body });
}

export interface AdminListInvoicesArgs {
  query?: {
    company_id?: number;
    status?: InvoiceStatus;
    page?: number;
    page_size?: number;
  };
}

export function adminListInvoices(client: Client, args: AdminListInvoicesArgs = {}): Promise<{
  list: Invoice[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/invoices`, { query: args.query });
}

export interface AdminIssueInvoiceArgs {
  id: number;
  body: {
  invoice_no: string;
  file_url?: string;
  issued_at?: string | null;
};
}

export function adminIssueInvoice(client: Client, args: AdminIssueInvoiceArgs): Promise<Invoice> {
  return client.request("POST", `/admin/v1/invoices/${args.id}/issue`, { body: args.body });
}

export interface AdminRejectInvoiceArgs {
  id: number;
  body: {
  reason: string;
};
}

export function adminRejectInvoice(client: Client, args: AdminRejectInvoiceArgs): Promise<Invoice> {
  return client.request("POST", `/admin/v1/invoices/${args.id}/reject`, { body: args.body });
}

export interface PaymentCallbackArgs {
  channel: "wechat" | "alipay";
  headers?: Record<string, string>;
  body: {
  [key: string]: unknown;
};
}

export function paymentCallback(client: Client, args: PaymentCallbackArgs): Promise<{
  [key: string]: unknown;
}> {
  return client.request("POST", `/payments/callback/${args.channel}`, { headers: args.headers, body: args.body });
}

export interface AdminListPackagesArgs {
  query?: {
    include_quota?: boolean;
  };
}

export function adminListPackages(client: Client, args: AdminListPackagesArgs = {}): Promise<{
  list: Package[];
}> {
  return client.request("GET", `/admin/v1/packages`, { query: args.query });
}

export interface AdminListSubscriptionsArgs {
  query?: {
    company_id?: number;
    status?: "active" | "expired" | "cancelled";
    page?: number;
    page_size?: number;
  };
}

export function adminListSubscriptions(client: Client, args: AdminListSubscriptionsArgs = {}): Promise<{
  list: AdminSubscription[];
  total?: number;
  page: number;
  page_size: number;
}> {
  return client.request("GET", `/admin/v1/subscriptions`, { query: args.query });
}

export interface AdminCancelSubscriptionArgs {
  id: number;
}

export function adminCancelSubscription(client: Client, args: AdminCancelSubscriptionArgs): Promise<{
  id: number;
  status: "active" | "expired" | "cancelled";
}> {
  return client.request("POST", `/admin/v1/subscriptions/${args.id}/cancel`);
}

export interface AdminCreatePackageOrderArgs {
  company_id: number;
  headers?: Record<string, string>;
  body: AdminPackageOrderRequest;
}

export function adminCreatePackageOrder(client: Client, args: AdminCreatePackageOrderArgs): Promise<AdminPackageOrderResult> {
  return client.request("POST", `/admin/v1/companies/${args.company_id}/package-orders`, { headers: args.headers, body: args.body });
}
