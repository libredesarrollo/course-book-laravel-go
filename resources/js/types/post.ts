import type { Category } from './category';

export interface Post {
    id: number;
    category_id: number;
    title: string;
    slug: string;
    date: string;
    image: string | null;
    description: string | null;
    text: string | null;
    posted: boolean;
    type: string;
    created_at: string;
    updated_at: string;
    category?: Category;
}
