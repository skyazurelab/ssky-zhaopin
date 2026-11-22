import {
  ApiError,
  apiGetJobPost,
  apiListJobPosts,
  apiLogin,
  apiListRegions,
  createClient,
} from '../src/index';

const client = createClient({
  baseUrl: 'http://127.0.0.1:8080',
  getToken: () => globalThis.localStorage?.getItem('access_token') ?? null,
});

export async function demo(): Promise<void> {
  try {
    const session = await apiLogin(client, {
      body: { mobile: '13800000000', password: 'demo1234' },
    });
    console.log('tenant:', session.tenant.name, 'user:', session.user.nickname);

    const regions = await apiListRegions(client, { query: { level: 'city' } });
    console.log('cities:', regions.list.length);

    const page = await apiListJobPosts(client, {
      query: { keyword: 'Go', city_code: '310100', page: 1, page_size: 20 },
    });
    if (page.list.length === 0) return;

    const detail = await apiGetJobPost(client, { id: page.list[0].id });
    console.log(detail.job.title, detail.company.name, detail.job.salary?.min_cent);
  } catch (error) {
    if (error instanceof ApiError) {
      console.error('api error', error.status, error.code, error.message, error.traceId);
    } else {
      throw error;
    }
  }
}