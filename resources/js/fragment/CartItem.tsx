import { router } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Input, Label } from '../components/ui';
import type { Post } from '../types/post';

interface Props {
    post: Pick<Post, 'id' | 'title'>;
    pcount?: string;
    active?: boolean;
}

export default function CartItem({ post, pcount = '1', active = false }: Props) {
    const [count, setCount] = useState(pcount);

    function submit() {
        router.post(`/shop/add/${post.id}/${count}`, {}, { preserveScroll: true });
    }

    const title = post.title.length > 20 ? `${post.title.slice(0, 20)}...` : post.title;

    return (
        <div className="flex items-center gap-3 rounded-lg border border-gray-200 bg-white p-3 transition-shadow hover:shadow-md dark:border-gray-700 dark:bg-gray-800">
            <div className="min-w-0 flex-1">
                <Label className={`block truncate text-sm font-medium ${active ? 'font-bold text-red-600' : ''}`}>
                    {title}
                </Label>
                <Input
                    type="number"
                    min="1"
                    value={count}
                    onChange={(event) => setCount(event.target.value)}
                    className="mt-1 h-9 w-24"
                />
            </div>
            <Button className="btn-sm shrink-0" onClick={submit}>
                Update
            </Button>
        </div>
    );
}
