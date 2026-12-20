import { Deferred, Head, Link } from '@inertiajs/react';

import { ButtonLink, Input, Label, Select } from '../../components/ui';
import { useFilters } from '../../hooks/useFilters';
import WebLayout from '../../layouts/WebLayout';
import type { Category } from '../../types/category';
import type { Post } from '../../types/post';

type PaginatedPosts = {
    data: Post[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    links: { url: string | null; label: string; active: boolean }[];
};

interface Props {
    posts?: PaginatedPosts;
    categories: Category[];
    filters: {
        type?: string;
        category_id?: string;
        from?: string;
        to?: string;
        search?: string;
        sortColumn?: string;
        sortDirection?: 'asc' | 'desc';
    };
}

const types = ['advert', 'post', 'course', 'movie'];

export default function BlogIndex({ posts, categories, filters }: Props) {
    const { filters: values, applyFilters } = useFilters('/blog', {
        type: filters.type ?? '',
        category_id: filters.category_id ?? '',
        from: filters.from ?? '',
        to: filters.to ?? '',
        search: filters.search ?? '',
        sortColumn: filters.sortColumn ?? 'id',
        sortDirection: filters.sortDirection ?? 'desc',
    });

    return (
        <WebLayout>
            <Head title="Blog" />

            <section>
                <div className="mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                    <div>
                        <Label htmlFor="type">Tipo</Label>
                        <Select
                            id="type"
                            value={values.type}
                            onChange={(event) => applyFilters({ type: event.target.value })}
                        >
                            <option value="">Todos</option>
                            {types.map((type) => (
                                <option key={type} value={type}>
                                    {type}
                                </option>
                            ))}
                        </Select>
                    </div>

                    <div>
                        <Label htmlFor="category_id">Categoría</Label>
                        <Select
                            id="category_id"
                            value={values.category_id}
                            onChange={(event) => applyFilters({ category_id: event.target.value })}
                        >
                            <option value="">Todas</option>
                            {categories.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.title}
                                </option>
                            ))}
                        </Select>
                    </div>

                    <div>
                        <Label htmlFor="search">Buscar</Label>
                        <Input
                            id="search"
                            type="search"
                            value={values.search}
                            onChange={(event) => applyFilters({ search: event.target.value }, 300)}
                        />
                    </div>

                    <div>
                        <Label htmlFor="from">Desde</Label>
                        <Input
                            id="from"
                            type="date"
                            value={values.from}
                            onChange={(event) => applyFilters({ from: event.target.value })}
                        />
                    </div>

                    <div>
                        <Label htmlFor="to">Hasta</Label>
                        <Input
                            id="to"
                            type="date"
                            value={values.to}
                            onChange={(event) => applyFilters({ to: event.target.value })}
                        />
                    </div>
                </div>

                <div className="mb-8">
                    <ButtonLink href="/blog" variant="secondary">
                        Limpiar
                    </ButtonLink>
                </div>

                <div className="h-[500px]" aria-hidden="true" />

                <Deferred
                    data="posts"
                    fallback={<div className="text-center text-sm text-gray-500">Cargando posts...</div>}
                >
                    <div className="flex flex-col gap-12">
                        {posts?.data.map((post) => (
                            <article key={post.id} className="p-3">
                                <h2 className="mb-3 text-center text-4xl">{post.title}</h2>
                                <p className="text-center text-sm font-bold uppercase tracking-widest text-gray-500">
                                    {post.date ? post.date.slice(0, 10) : post.created_at.slice(0, 10)}
                                </p>

                                <img
                                    className="my-4 w-full rounded-md shadow-md"
                                    src={post.image ? `/image/post/${post.image}` : '/image/default.jpg'}
                                    alt={post.title}
                                />

                                {post.description && <p className="mx-4">{post.description}</p>}

                                <div className="mt-7 flex justify-center">
                                    <Link
                                        href={`/blog/${post.slug}`}
                                        className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                                    >
                                        Leer más
                                    </Link>
                                </div>

                                <hr className="my-16" />
                            </article>
                        ))}
                    </div>
                </Deferred>
            </section>
        </WebLayout>
    );
}
