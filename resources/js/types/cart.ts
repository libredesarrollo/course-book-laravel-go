import type { Post } from './post';

export interface CartItem {
    post: Pick<Post, 'id' | 'title'>;
    count: number;
}

export type Cart = Record<string, CartItem>;
