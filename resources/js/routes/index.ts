import { defineRoute } from '@/lib/route';

export const home = defineRoute('/');
export const dashboard = defineRoute('/dashboard');
export const login = defineRoute('/login');
export const register = defineRoute('/register');
export const logout = defineRoute('/logout', 'post');
