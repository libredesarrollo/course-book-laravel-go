import { Form } from '@inertiajs/react';

import { Button, Input, Label, Select, Textarea } from '../../../components/ui';
import ContactLayout from '../../../layouts/ContactLayout';

export interface ContactGeneral {
    id: number;
    subject: string;
    type: string;
    message: string;
}

interface Props {
    contactGeneral?: ContactGeneral;
}

export default function GeneralForm({ contactGeneral }: Props) {
    const action = contactGeneral ? `/contact/general/${contactGeneral.id}` : '/contact/general';
    const method = contactGeneral ? 'put' : 'post';

    return (
        <ContactLayout>
            <h1 className="mb-6 text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">
                {contactGeneral ? 'Editar contacto' : 'Contacto'}
            </h1>

            <Form action={action} method={method} className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Label htmlFor="subject">Asunto</Label>
                            <Input
                                id="subject"
                                name="subject"
                                type="text"
                                defaultValue={contactGeneral?.subject ?? ''}
                                required
                                autoFocus
                            />
                            {errors.subject && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.subject}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="message">Mensaje</Label>
                            <Textarea
                                id="message"
                                name="message"
                                rows={5}
                                defaultValue={contactGeneral?.message ?? ''}
                                required
                            />
                            {errors.message && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.message}</p>
                            )}
                        </div>

                        <div>
                            <Label htmlFor="type">Tipo</Label>
                            <Select id="type" name="type" defaultValue={contactGeneral?.type ?? 'company'} required>
                                <option value="company">Empresa</option>
                                <option value="person">Persona</option>
                            </Select>
                            {errors.type && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.type}</p>
                            )}
                        </div>

                        <Button type="submit" variant="success" disabled={processing}>
                            {processing ? 'Guardando...' : 'Guardar'}
                        </Button>
                    </>
                )}
            </Form>
        </ContactLayout>
    );
}
