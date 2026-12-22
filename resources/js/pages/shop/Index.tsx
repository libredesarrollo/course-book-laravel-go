import { Head } from '@inertiajs/react';

import Cart from '../../fragment/Cart';
import WebLayout from '../../layouts/WebLayout';

export default function ShopIndex() {
    return (
        <WebLayout>
            <Head title="Shopping Cart" />

            <div className="mx-auto mt-10 max-w-2xl">
                <div className="rounded-xl border border-gray-200 bg-white p-6 shadow-sm dark:border-gray-800 dark:bg-gray-900">
                    <div className="mb-6 flex items-center gap-3 border-b border-gray-200 pb-4 dark:border-gray-700">
                        <div className="rounded-full bg-violet-100 p-2 dark:bg-violet-900/30">
                            <svg
                                xmlns="http://www.w3.org/2000/svg"
                                width="24"
                                height="24"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="2"
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                className="h-6 w-6 text-violet-600 dark:text-violet-400"
                            >
                                <circle cx="8" cy="21" r="1" />
                                <circle cx="19" cy="21" r="1" />
                                <path d="M2.05 2.05h2l2.66 12.42a2 2 0 0 0 2 1.58h9.78a2 2 0 0 0 1.95-1.57l1.65-7.43H5.12" />
                            </svg>
                        </div>
                        <h3 className="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">
                            Shopping Cart
                        </h3>
                    </div>

                    <Cart />
                </div>
            </div>
        </WebLayout>
    );
}
