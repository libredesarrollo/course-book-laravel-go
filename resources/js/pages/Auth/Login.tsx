import { Form, Link } from '@inertiajs/react';

import { Button, Input, Label } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout title="Iniciar sesión" subtitle="Accede con tu correo y contraseña.">
            <Form action="/login" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Label htmlFor="email">Correo electrónico</Label>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                placeholder="tu@correo.com"
                                required
                                autoFocus
                            />
                            {errors.email && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.email}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="password">Contraseña</Label>
                            <Input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                            />
                            {errors.password && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.password}</p>
                            )}
                        </div>

                        <label className="flex items-center gap-2 text-sm text-gray-600 dark:text-gray-300">
                            <input
                                name="remember"
                                type="checkbox"
                                value="on"
                                className="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-600 dark:border-gray-700 dark:bg-gray-900"
                            />
                            Recordarme
                        </label>

                        <Button type="submit" variant="primary" className="w-full" disabled={processing}>
                            {processing ? 'Entrando...' : 'Entrar'}
                        </Button>
                    </>
                )}
            </Form>

            <p className="mt-6 text-center text-sm text-gray-500 dark:text-gray-400">
                ¿No tienes cuenta?{' '}
                <Link href="/register" className="font-medium text-blue-600 hover:underline dark:text-blue-400">
                    Regístrate
                </Link>
            </p>
        </AuthLayout>
    );
}
