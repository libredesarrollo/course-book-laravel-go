import { Form } from '@inertiajs/react';

import { Button, Label, Textarea } from '../../../components/ui';
import ContactLayout from '../../../layouts/ContactLayout';

export interface ContactDetail {
    id: number;
    extra: string;
    contact_general_id: number;
}

interface Props {
    contactGeneralId: number;
    contactDetail?: ContactDetail;
    onBack: () => void;
}

export default function DetailForm({ contactGeneralId, contactDetail, onBack }: Props) {
    const action = contactDetail ? `/contact/detail/${contactDetail.id}` : '/contact/detail';
    const method = contactDetail ? 'put' : 'post';

    return (
        <ContactLayout>
            <h2 className="mb-6 text-xl font-semibold tracking-tight text-gray-900 dark:text-white">Detalle final</h2>

            <Form action={action} method={method} className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="contact_general_id" value={contactGeneralId} />

                        <div>
                            <Label htmlFor="extra">Extra</Label>
                            <Textarea
                                id="extra"
                                name="extra"
                                rows={5}
                                defaultValue={contactDetail?.extra ?? ''}
                                required
                            />
                            {errors.extra && (
                                <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.extra}</p>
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
