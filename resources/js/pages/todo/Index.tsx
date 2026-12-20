import { Head, router, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';

import { Button, Input } from '../../components/ui';
import WebLayout from '../../layouts/WebLayout';
import type { Todo } from '../../types/todo';

interface Props {
    todos: Todo[];
}

export default function TodoIndex({ todos }: Props) {
    const [items, setItems] = useState(todos);
    const [editingId, setEditingId] = useState<number | null>(null);
    const [draggingId, setDraggingId] = useState<number | null>(null);
    const [notice, setNotice] = useState<{ message: string; tone: 'success' | 'error' } | null>(null);

    const createForm = useForm({ name: '' });
    const editForm = useForm({ name: '' });

    useEffect(() => {
        setItems(todos);
    }, [todos]);

    function notify(message: string, tone: 'success' | 'error' = 'success') {
        setNotice({ message, tone });
    }

    function create(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        createForm.post('/todo/store', {
            preserveScroll: true,
            onSuccess: () => {
                createForm.reset('name');
                notify('Todo created');
            },
        });
    }

    function startEdit(todo: Todo) {
        setEditingId(todo.id);
        editForm.setData('name', todo.name);
        editForm.clearErrors();
    }

    function update(todo: Todo) {
        editForm.put(`/todo/update/${todo.id}`, {
            preserveScroll: true,
            onSuccess: () => {
                setEditingId(null);
                notify('Todo updated');
            },
        });
    }

    function remove(todo?: Todo) {
        const message = todo ? '¿Eliminar este todo?' : '¿Eliminar todos los todos?';
        if (!window.confirm(message)) {
            return;
        }

        router.delete(todo ? `/todo/destroy/${todo.id}` : '/todo/destroy', {
            preserveScroll: true,
            onSuccess: () => notify(todo ? 'Todo deleted' : 'Todos deleted'),
        });
    }

    function toggleStatus(todo: Todo) {
        const status = todo.status ? '0' : '1';

        router
            .optimistic((props) => {
                const current = (props as { todos: Todo[] }).todos;

                return {
                    todos: current.map((item) => (item.id === todo.id ? { ...item, status: status === '1' } : item)),
                };
            })
            .post(
                `/todo/status/${todo.id}`,
                { status },
                {
                    preserveScroll: true,
                    onSuccess: () => notify('Todo actualizado'),
                    onError: () => notify('Error de validación o lógica', 'error'),
                },
            );
    }

    function reorder(target: Todo) {
        if (draggingId === null || draggingId === target.id) {
            return;
        }

        const from = items.findIndex((item) => item.id === draggingId);
        const to = items.findIndex((item) => item.id === target.id);
        if (from === -1 || to === -1) {
            return;
        }

        const next = [...items];
        const [moved] = next.splice(from, 1);
        next.splice(to, 0, moved);
        setItems(next);
        setDraggingId(null);

        router.post(
            '/todo/order',
            { ids: next.map((item) => item.id) },
            {
                preserveScroll: true,
                onError: () => {
                    setItems(todos);
                    notify('No se pudo reordenar', 'error');
                },
            },
        );
    }

    return (
        <WebLayout>
            <Head title="Todo" />

            {notice && (
                <div
                    className={`mb-4 rounded-md border px-4 py-2 text-sm ${
                        notice.tone === 'error'
                            ? 'border-red-200 bg-red-50 text-red-700 dark:border-red-900 dark:bg-red-950 dark:text-red-300'
                            : 'border-green-200 bg-green-50 text-green-700 dark:border-green-900 dark:bg-green-950 dark:text-green-300'
                    }`}
                >
                    {notice.message}
                </div>
            )}

            <div className="mx-auto mt-10 max-w-2xl rounded-lg border border-gray-200 bg-white p-6 shadow-sm dark:border-gray-800 dark:bg-gray-900">
                <div className="mb-4 flex items-center justify-between">
                    <h1 className="text-2xl font-bold">App To Do</h1>
                    <Button variant="danger" onClick={() => remove()}>
                        Delete All
                    </Button>
                </div>

                <form onSubmit={create} className="mb-2 flex gap-2">
                    <div className="flex-1">
                        <Input
                            value={createForm.data.name}
                            onChange={(event) => createForm.setData('name', event.target.value)}
                            placeholder="What needs to be done?"
                            className={createForm.errors.name ? 'border-red-500 bg-red-50' : ''}
                        />
                    </div>
                    <Button type="submit" disabled={createForm.processing}>
                        {createForm.processing ? 'Guardando...' : 'Send'}
                    </Button>
                </form>
                {createForm.errors.name && (
                    <p className="mb-2 text-sm text-red-600 dark:text-red-400">{createForm.errors.name}</p>
                )}

                <ul>
                    {items.map((todo) => (
                        <li
                            key={todo.id}
                            draggable
                            onDragStart={() => setDraggingId(todo.id)}
                            onDragOver={(event) => event.preventDefault()}
                            onDrop={() => reorder(todo)}
                            onDragEnd={() => setDraggingId(null)}
                            className="group mt-2 flex items-center rounded-lg border border-gray-200 bg-white px-4 py-3 shadow-sm dark:border-gray-700 dark:bg-gray-800"
                        >
                            <span className="mr-2 cursor-grab text-gray-400" aria-hidden="true">
                                ::
                            </span>

                            <button
                                type="button"
                                onClick={() => toggleStatus(todo)}
                                aria-label={todo.status ? 'Marcar como pendiente' : 'Marcar como completado'}
                                className="focus:outline-none"
                            >
                                <svg
                                    xmlns="http://www.w3.org/2000/svg"
                                    viewBox="0 0 24 24"
                                    strokeWidth="2"
                                    className="size-6 transition-colors"
                                    stroke={todo.status ? '#10b981' : 'currentColor'}
                                    fill="none"
                                >
                                    {todo.status ? (
                                        <path
                                            strokeLinecap="round"
                                            strokeLinejoin="round"
                                            d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z"
                                        />
                                    ) : (
                                        <path
                                            strokeLinecap="round"
                                            strokeLinejoin="round"
                                            d="M15 12H9m12 0a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z"
                                        />
                                    )}
                                </svg>
                            </button>

                            <div className="ml-3 flex-1">
                                {editingId === todo.id ? (
                                    <Input
                                        value={editForm.data.name}
                                        onChange={(event) => editForm.setData('name', event.target.value)}
                                        onBlur={() => setEditingId(null)}
                                        onKeyDown={(event) => {
                                            if (event.key === 'Enter') {
                                                event.preventDefault();
                                                update(todo);
                                            }
                                            if (event.key === 'Escape') {
                                                setEditingId(null);
                                            }
                                        }}
                                        autoFocus
                                    />
                                ) : (
                                    <span
                                        onClick={() => startEdit(todo)}
                                        className={`block cursor-pointer ${
                                            todo.status ? 'text-gray-400 line-through' : ''
                                        }`}
                                    >
                                        {todo.name}
                                    </span>
                                )}
                                {editingId === todo.id && editForm.errors.name && (
                                    <p className="mt-1 text-sm text-red-600 dark:text-red-400">
                                        {editForm.errors.name}
                                    </p>
                                )}
                            </div>

                            <Button
                                variant="danger"
                                onClick={() => remove(todo)}
                                className="opacity-0 transition-opacity group-hover:opacity-100"
                                aria-label={`Eliminar ${todo.name}`}
                            >
                                Delete
                            </Button>
                        </li>
                    ))}
                </ul>
            </div>
        </WebLayout>
    );
}
