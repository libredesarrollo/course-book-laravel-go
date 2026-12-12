import type { Category } from './category';

export interface Post {
    id: number;
    category_id: number;
    title: string;
    slug: string;
    description: string | null;
    posted: boolean;
    created_at: string;
    updated_at: string;
    category?: Category;
}
