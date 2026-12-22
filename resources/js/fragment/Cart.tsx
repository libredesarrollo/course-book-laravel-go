import { usePage } from '@inertiajs/react';

import type { Cart } from '../types/cart';
import CartItem from './CartItem';

export default function Cart({ myItemId = 0 }: { myItemId?: number }) {
    const { props } = usePage<{ cart: Cart }>();

    return (
        <div className="space-y-3">
            {Object.entries(props.cart ?? {}).map(([key, item]) => (
                <div
                    key={key}
                    className="-mx-2 rounded-lg px-2 transition-all duration-300 hover:bg-gray-50 dark:hover:bg-gray-700/50"
                >
                    <CartItem post={item.post} pcount={String(item.count)} active={myItemId === item.post.id} />
                </div>
            ))}
        </div>
    );
}
