import { defineRoute } from '@/lib/route';

export const edit = defineRoute('/settings/profile');
export const update = defineRoute('/settings/profile', 'patch');
export const destroy = defineRoute('/settings/profile', 'delete');
