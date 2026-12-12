import { Form, Link } from '@inertiajs/react';

import { Button, Input, Label } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout title="Crear cuenta" subtitle="Regístrate para empezar a usar la aplicación.">
            <Form action="/register" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Label htmlFor="name">Nombre</Label>
                            <Input id="name" name="name" type="text" autoComplete="name" required autoFocus />
                            {errors.name && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.name}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="email">Correo electrónico</Label>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                placeholder="tu@correo.com"
                                required
                            />
                            {errors.email && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.email}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="password">Contraseña</Label>
                            <Input id="password" name="password" type="password" autoComplete="new-password" required />
                            {errors.password && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.password}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="password_confirmation">Confirmar contraseña</Label>
                            <Input
                                id="password_confirmation"
                                name="password_confirmation"
                                type="password"
                                autoComplete="new-password"
                                required
                            />
                        </div>

                        <Button type="submit" variant="primary" className="w-full" disabled={processing}>
                            {processing ? 'Creando cuenta...' : 'Crear cuenta'}
                        </Button>
                    </>
                )}
            </Form>

            <p className="mt-6 text-center text-sm text-gray-500 dark:text-gray-400">
                ¿Ya tienes cuenta?{' '}
                <Link href="/login" className="font-medium text-blue-600 hover:underline dark:text-blue-400">
                    Inicia sesión
                </Link>
            </p>
        </AuthLayout>
    );
}
