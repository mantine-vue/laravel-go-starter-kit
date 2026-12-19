/**
 * A tiny, typed stand-in for Laravel Wayfinder.
 *
 * Laravel for Go doesn't generate Wayfinder helpers, so the route modules in
 * `resources/js/routes` are written by hand with `defineRoute`. Each helper
 * keeps Wayfinder's shape, so pages can pass `dashboard()` to `<Link href>`
 * and `v-bind="store.form()"` to Inertia's `<Form>`. Keep the paths in sync
 * with `routes/web.go`.
 */
export type RouteMethod = 'get' | 'post' | 'put' | 'patch' | 'delete';

export type RouteQuery = Record<
    string,
    string | number | boolean | null | undefined
>;

export type RouteOptions = {
    query?: RouteQuery;
};

export type RouteDefinition<M extends RouteMethod = RouteMethod> = {
    url: string;
    method: M;
};

export type RouteFormDefinition<M extends RouteMethod = RouteMethod> = {
    action: string;
    method: M;
};

export type Route<M extends RouteMethod = RouteMethod> = {
    (options?: RouteOptions): RouteDefinition<M>;
    url: (options?: RouteOptions) => string;
    form: (options?: RouteOptions) => RouteFormDefinition<M>;
    definition: { methods: [M]; url: string };
};

function withQuery(path: string, options?: RouteOptions): string {
    const params = new URLSearchParams();

    for (const [key, value] of Object.entries(options?.query ?? {})) {
        if (value === null || value === undefined) {
            continue;
        }

        params.set(
            key,
            typeof value === 'boolean' ? (value ? '1' : '0') : String(value),
        );
    }

    const query = params.toString();

    return query ? `${path}?${query}` : path;
}

export function defineRoute<M extends RouteMethod = 'get'>(
    path: string,
    method: M = 'get' as M,
): Route<M> {
    const url = (options?: RouteOptions) => withQuery(path, options);

    return Object.assign(
        (options?: RouteOptions): RouteDefinition<M> => ({
            url: url(options),
            method,
        }),
        {
            url,
            form: (options?: RouteOptions): RouteFormDefinition<M> => ({
                action: url(options),
                method,
            }),
            definition: { methods: [method] as [M], url: path },
        },
    );
}
