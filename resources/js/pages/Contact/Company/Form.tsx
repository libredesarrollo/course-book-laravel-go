import { Form } from '@inertiajs/react';

import { Button, Input, Label, Select, Textarea } from '../../../components/ui';
import ContactLayout from '../../../layouts/ContactLayout';

export interface ContactCompany {
    id: number;
    name: string;
    identification: string;
    email: string;
    choices: string;
    extra: string;
    contact_general_id: number;
}

interface Props {
    contactGeneralId: number;
    contactCompany?: ContactCompany;
    onBack: () => void;
}

export default function CompanyForm({ contactGeneralId, contactCompany, onBack }: Props) {
    const action = contactCompany ? `/contact/company/${contactCompany.id}` : '/contact/company';
    const method = contactCompany ? 'put' : 'post';

    return (
        <ContactLayout>
            <h2 className="mb-6 text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
                Datos de empresa
            </h2>

            <Form action={action} method={method} className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="contact_general_id" value={contactGeneralId} />

                        <div>
                            <Label htmlFor="name">Nombre</Label>
                            <Input
                                id="name"
                                name="name"
                                type="text"
                                defaultValue={contactCompany?.name ?? ''}
                                required
                                autoFocus
                            />
                            {errors.name && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.name}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="identification">Identificación</Label>
                            <Input
                                id="identification"
                                name="identification"
                                type="text"
                                defaultValue={contactCompany?.identification ?? ''}
                                required
                            />
                            {errors.identification && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.identification}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="email">Correo</Label>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                defaultValue={contactCompany?.email ?? ''}
                                required
                            />
                            {errors.email && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.email}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="extra">Extra</Label>
                            <Textarea
                                id="extra"
                                name="extra"
                                rows={4}
                                defaultValue={contactCompany?.extra ?? ''}
                                required
                            />
                            {errors.extra && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.extra}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="choices">Interés</Label>
                            <Select
                                id="choices"
                                name="choices"
                                defaultValue={contactCompany?.choices ?? 'advert'}
                                required
                            >
                                <option value="advert">Anuncio</option>
                                <option value="post">Post</option>
                                <option value="course">Curso</option>
                                <option value="movie">Película</option>
                                <option value="other">Otro</option>
                            </Select>
                            {errors.choices && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.choices}</p>
                            )}
                        </div>

                        <div className="flex items-center gap-3">
                            <Button type="submit" variant="success" disabled={processing}>
                                {processing ? 'Guardando...' : 'Guardar'}
                            </Button>
                            <Button type="button" variant="secondary" onClick={onBack}>
                                Atrás
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </ContactLayout>
    );
}
