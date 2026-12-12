import type { RouteRecordRaw } from 'vue-router'

const AdminLayout = () => import('@/layouts/AdminLayout.vue')
const PlatformLayout = () => import('@/layouts/PlatformLayout.vue')

export const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { public: true, title: '登录' }
  },
  {
    path: '/platform/login',
    name: 'platform-login',
    component: () => import('@/views/auth/PlatformLogin.vue'),
    meta: { public: true, scope: 'platform', title: '平台登录' }
  },
  {
    path: '/auth/impersonate',
    name: 'impersonate',
    component: () => import('@/views/auth/Impersonate.vue'),
    meta: { public: true, title: '平台代登录' }
  },
  {
    path: '/',
    component: AdminLayout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'dashboard',
        component: () => import('@/views/dashboard/Index.vue'),
        meta: { permission: 'dashboard', title: '工作台' }
      },
      {
        path: 'recruit',
        redirect: '/recruit/jobs',
        meta: { title: '招聘管理' }
      },
      {
        path: 'recruit/jobs',
        name: 'recruit-jobs',
        component: () => import('@/views/recruit/Jobs.vue'),
        meta: { permission: 'job_post.list', title: '职位管理' }
      },
      {
        path: 'recruit/jobs/:id',
        name: 'recruit-job-detail',
        component: () => import('@/views/recruit/JobDetail.vue'),
        meta: { permission: 'job_post.view', title: '职位详情' }
      },
      {
        path: 'recruit/companies',
        name: 'recruit-companies',
        component: () => import('@/views/recruit/Companies.vue'),
        meta: { permission: 'company.list', title: '企业管理' }
      },
      {
        path: 'companies',
        redirect: '/recruit/companies'
      },
      {
        path: 'recruit/companies/:id',
        name: 'recruit-company-detail',
        component: () => import('@/views/recruit/CompanyDetail.vue'),
        meta: { permission: 'company.view', title: '企业详情' }
      },
      {
        path: 'recruit/resumes',
        name: 'recruit-resumes',
        component: () => import('@/views/recruit/Resumes.vue'),
        meta: { permission: 'resume.list', title: '简历库' }
      },
      {
        path: 'recruit/resumes/:id',
        name: 'recruit-resume-detail',
        component: () => import('@/views/recruit/ResumeDetail.vue'),
        meta: { permission: 'resume.view', title: '简历详情' }
      },
      {
        path: 'recruit/applications',
        name: 'recruit-applications',
        component: () => import('@/views/recruit/Applications.vue'),
        meta: { permission: 'application.list', title: '投递管理' }
      },
      {
        path: 'recruit/applications/:id',
        name: 'recruit-application-detail',
        component: () => import('@/views/recruit/ApplicationDetail.vue'),
        meta: { permission: 'application.view', title: '投递详情' }
      },
      {
        path: 'recruit/interviews',
        name: 'recruit-interviews',
        component: () => import('@/views/recruit/Interviews.vue'),
        meta: { permission: 'interview.list', title: '面试管理' }
      },
      {
        path: 'recruit/job-seekers',
        name: 'recruit-job-seekers',
        component: () => import('@/views/recruit/JobSeekers.vue'),
        meta: { permission: 'user.list', title: '求职者管理' }
      },
      {
        path: 'recruit/job-seekers/:id',
        name: 'recruit-job-seeker-detail',
        component: () => import('@/views/recruit/JobSeekerDetail.vue'),
        meta: { permission: 'user.view', title: '求职者详情' }
      },
      {
        path: 'content/articles',
        name: 'content-articles',
        component: () => import('@/views/content/Articles.vue'),
        meta: { permission: 'article.read', title: '资讯管理' }
      },
      {
        path: 'content/articles/new',
        name: 'content-article-new',
        component: () => import('@/views/content/ArticleEdit.vue'),
        meta: { permission: 'article.create', title: '新建资讯' }
      },
      {
        path: 'content/articles/:id',
        name: 'content-article-edit',
        component: () => import('@/views/content/ArticleEdit.vue'),
        meta: { permission: 'article.update', title: '编辑资讯' }
      },
      {
        path: 'content/banners',
        name: 'content-banners',
        component: () => import('@/views/content/Banners.vue'),
        meta: { permission: 'banner.list', title: '广告位' }
      },
      {
        path: 'content/agreements',
        name: 'content-agreements',
        component: () => import('@/views/content/Agreements.vue'),
        meta: { permission: 'agreement.read', title: '协议管理' }
      },
      {
        path: 'system/agreements',
        redirect: '/content/agreements'
      },
      {
        path: 'content/agreements/:id',
        name: 'content-agreement-edit',
        component: () => import('@/views/content/AgreementEdit.vue'),
        meta: { permission: 'agreement.update', title: '编辑协议' }
      },
      {
        path: 'content/job-fairs',
        name: 'content-job-fairs',
        component: () => import('@/views/content/JobFairs.vue'),
        meta: { permission: 'job_fair.read', title: '招聘会' }
      },
      {
        path: 'content/job-fairs/:id',
        name: 'content-job-fair-detail',
        component: () => import('@/views/content/JobFairDetail.vue'),
        meta: { permission: 'job_fair.read', title: '招聘会详情' }
      },
      {
        path: 'content/moderation',
        name: 'content-moderation',
        component: () => import('@/views/content/Moderation.vue'),
        meta: { permission: 'moderation.queue', title: '内容审核' }
      },
      {
        path: 'content/live-rooms',
        name: 'content-live-rooms',
        component: () => import('@/views/content/LiveRooms.vue'),
        meta: { permission: 'live_room.read', title: '直播管理' }
      },
      {
        path: 'content/red-packets',
        name: 'content-red-packets',
        component: () => import('@/views/content/RedPackets.vue'),
        meta: { permission: 'red_packet.read', title: '红包活动' }
      },
      {
        path: 'content/distribution',
        name: 'content-distribution',
        component: () => import('@/views/content/Distribution.vue'),
        meta: { permission: 'distribution.read', title: '分销记录' }
      },
      {
        path: 'content/announcements',
        name: 'content-announcements',
        component: () => import('@/views/content/Announcements.vue'),
        meta: { permission: 'notice', title: '公告管理' }
      },
      {
        path: 'finance/orders',
        name: 'finance-orders',
        component: () => import('@/views/finance/Orders.vue'),
        meta: { permission: 'order.list', title: '订单管理' }
      },
      {
        path: 'finance/orders/:id',
        name: 'finance-order-detail',
        component: () => import('@/views/finance/OrderDetail.vue'),
        meta: { permission: 'order.view', title: '订单详情' }
      },
      {
        path: 'finance/invoices',
        name: 'finance-invoices',
        component: () => import('@/views/finance/Invoices.vue'),
        meta: { permission: 'invoice.list', title: '发票管理' }
      },
      {
        path: 'finance/plans',
        name: 'finance-plans',
        component: () => import('@/views/finance/Plans.vue'),
        meta: { permission: 'package.list', title: '套餐与订阅' }
      },
      {
        path: 'service/feedback',
        name: 'service-feedback',
        component: () => import('@/views/service/Feedback.vue'),
        meta: { permission: 'feedback.list', title: '意见反馈' }
      },
      {
        path: 'service/feedback/:id',
        name: 'service-feedback-detail',
        component: () => import('@/views/service/FeedbackDetail.vue'),
        meta: { permission: 'feedback.list', title: '反馈详情' }
      },
      {
        path: 'service/complaints',
        name: 'service-complaints',
        component: () => import('@/views/service/Complaints.vue'),
        meta: { permission: 'complaint.list', title: '举报投诉' }
      },
      {
        path: 'service/complaints/:id',
        name: 'service-complaint-detail',
        component: () => import('@/views/service/ComplaintDetail.vue'),
        meta: { permission: 'complaint.list', title: '投诉详情' }
      },
      {
        path: 'system/users',
        name: 'system-users',
        component: () => import('@/views/system/Users.vue'),
        meta: { permission: 'admin_user.read', title: '账号管理' }
      },
      {
        path: 'system/roles',
        name: 'system-roles',
        component: () => import('@/views/system/Roles.vue'),
        meta: { permission: 'role.read', title: '角色权限' }
      },
      {
        path: 'system/notifications',
        name: 'system-notifications',
        component: () => import('@/views/system/Notifications.vue'),
        meta: { permission: 'notification.send', title: '消息推送' }
      },
      {
        path: 'system/notification-templates',
        name: 'system-notification-templates',
        component: () => import('@/views/system/NotificationTemplates.vue'),
        meta: { permission: 'notification.template', title: '通知模板' }
      },
      {
        path: 'system/dictionaries',
        name: 'system-dictionaries',
        component: () => import('@/views/system/Dictionaries.vue'),
        meta: { permission: 'dictionary.update', title: '数据字典' }
      },
      {
        path: 'system/settings',
        name: 'system-settings',
        component: () => import('@/views/system/Settings.vue'),
        meta: { permission: 'setting.update', title: '参数设置' }
      },
      {
        path: 'system/audit-logs',
        name: 'system-audit-logs',
        component: () => import('@/views/system/AuditLogs.vue'),
        meta: { permission: 'audit_log', title: '操作日志' }
      },
      {
        path: 'system/sensitive-words',
        name: 'system-sensitive-words',
        component: () => import('@/views/system/SensitiveWords.vue'),
        meta: { permission: 'sensitive_word.read', title: '敏感词' }
      },
      {
        path: 'system/files',
        name: 'system-files',
        component: () => import('@/views/system/FileLibrary.vue'),
        meta: { permission: 'file.list', title: '文件库' }
      },
      {
        path: 'system/tasks/:id',
        name: 'system-task-detail',
        component: () => import('@/views/system/TaskDetail.vue'),
        meta: { permission: 'task.view', title: '异步任务' }
      }
    ]
  },
  {
    path: '/platform',
    component: PlatformLayout,
    redirect: '/platform/tenants',
    meta: { scope: 'platform' },
    children: [
      {
        path: 'tenants',
        name: 'platform-tenants',
        component: () => import('@/views/platform/Tenants.vue'),
        meta: { scope: 'platform', permission: 'platform_tenant', title: '租户管理' }
      },
      {
        path: 'tenants/:id',
        name: 'platform-tenant-detail',
        component: () => import('@/views/platform/TenantDetail.vue'),
        meta: { scope: 'platform', permission: 'platform_tenant', title: '租户详情' }
      },
      {
        path: 'packages',
        name: 'platform-packages',
        component: () => import('@/views/platform/Packages.vue'),
        meta: { scope: 'platform', permission: 'platform_package', title: '套餐模板' }
      },
      {
        path: 'packages/:id',
        name: 'platform-package-detail',
        component: () => import('@/views/platform/PackageEdit.vue'),
        meta: { scope: 'platform', permission: 'platform_package', title: '编辑套餐' }
      },
      {
        path: 'audit-logs',
        name: 'platform-audit-logs',
        component: () => import('@/views/platform/AuditLogs.vue'),
        meta: { scope: 'platform', permission: 'platform_audit_log', title: '平台审计' }
      }
    ]
  },
  {
    path: '/403',
    name: 'forbidden',
    component: () => import('@/views/auth/Forbidden.vue'),
    meta: { public: true, title: '无权访问' }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/auth/NotFound.vue'),
    meta: { public: true, title: '页面不存在' }
  }
]

/** 后端菜单 path 契约：这些 path 必须在前端注册表命中 */
export const REGISTERED_PATHS = routes.flatMap((route) => {
  const children = route.children ?? []
  const base = route.path === '/' ? '' : route.path
  return [
    ...(route.path === '/' ? [] : [route.path]),
    ...children.map((child) => (child.path.startsWith('/') ? child.path : `${base}/${child.path}`))
  ]
})

