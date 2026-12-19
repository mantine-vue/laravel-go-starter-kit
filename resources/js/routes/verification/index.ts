import { defineRoute } from '@/lib/route';

export const notice = defineRoute('/email/verify');
export const send = defineRoute('/email/verification-notification', 'post');
