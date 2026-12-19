import { defineRoute } from '@/lib/route';

export const request = defineRoute('/forgot-password');
export const email = defineRoute('/forgot-password', 'post');
export const update = defineRoute('/reset-password', 'post');
export const confirm = defineRoute('/user/confirm-password');
