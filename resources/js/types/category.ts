export interface CategoryPost {
    id: number;
    title: string;
    slug: string;
    description: string | null;
    posted: boolean;
    created_at: string;
    updated_at: string;
}

export interface Category {
    id: number;
    title: string;
    slug: string;
    posts_count?: number;
    created_at: string;
    updated_at: string;
    posts?: CategoryPost[];
}
