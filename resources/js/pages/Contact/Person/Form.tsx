import { Form } from '@inertiajs/react';

import { Button, Input, Label, Select, Textarea } from '../../../components/ui';
import ContactLayout from '../../../layouts/ContactLayout';

export interface ContactPerson {
    id: number;
    name: string;
    surname: string;
    choices: string;
    other: string | null;
    contact_general_id: number;
}

interface Props {
    contactGeneralId: number;
    contactPerson?: ContactPerson;
    onBack: () => void;
}

export default function PersonForm({ contactGeneralId, contactPerson, onBack }: Props) {
    const action = contactPerson ? `/contact/person/${contactPerson.id}` : '/contact/person';
    const method = contactPerson ? 'put' : 'post';

    return (
        <ContactLayout>
            <h2 className="mb-6 text-xl font-semibold tracking-tight text-gray-900 dark:text-white">
                Datos de persona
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
                                defaultValue={contactPerson?.name ?? ''}
                                required
                                autoFocus
                            />
                            {errors.name && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.name}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="surname">Apellido</Label>
                            <Input
                                id="surname"
                                name="surname"
                                type="text"
                                defaultValue={contactPerson?.surname ?? ''}
                                required
                            />
                            {errors.surname && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.surname}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="other">Otro</Label>
                            <Textarea
                                id="other"
                                name="other"
                                rows={4}
                                defaultValue={contactPerson?.other ?? ''}
                                required
                            />
                            {errors.other && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.other}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="choices">Interés</Label>
                            <Select
                                id="choices"
                                name="choices"
                                defaultValue={contactPerson?.choices ?? 'advert'}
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
