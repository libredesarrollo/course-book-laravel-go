import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppLayout from '../../../layouts/AppLayout';
import CompanyForm, { type ContactCompany } from '../Company/Form';
import DetailForm, { type ContactDetail } from '../Detail/Form';
import PersonForm, { type ContactPerson } from '../Person/Form';
import GeneralForm, { type ContactGeneral as ContactGeneralData } from './Form';

interface ContactGeneral extends ContactGeneralData {
    company?: ContactCompany | null;
    person?: ContactPerson | null;
    detail?: ContactDetail | null;
}

interface Props {
    step: number;
    contactGeneral?: ContactGeneral;
    [key: string]: unknown;
}

function stepLabel(active: boolean) {
    return active
        ? 'border-blue-600 bg-blue-600 text-white'
        : 'border-gray-200 bg-white text-gray-500 dark:border-gray-800 dark:bg-gray-900 dark:text-gray-400';
}

export default function Step({ step, contactGeneral }: Props) {
    const [currentStep, setCurrentStep] = useState<number>(step);

    // Sync with server-computed step after navigations (redirects/form submits).
    // Depends on the object reference so local "back" state isn't overwritten.
    useEffect(() => {
        setCurrentStep(step);
    }, [step, contactGeneral]);

    function backStep(value: number) {
        if (value === 2 && contactGeneral?.type) {
            setCurrentStep(contactGeneral.type === 'person' ? 2.5 : 2);
            return;
        }
        setCurrentStep(value);
    }

    const showStepper = currentStep !== 4;

    return (
        <AppLayout>
            <Head title="Contacto" />

            {showStepper && (
                <div className="mb-8 flex justify-center">
                    <div className="flex flex-col gap-2 sm:flex-row">
                        <div
                            className={`rounded-md border px-4 py-2 text-sm font-medium ${stepLabel(currentStep === 1)}`}
                        >
                            Paso 1
                        </div>
                        <div
                            className={`rounded-md border px-4 py-2 text-sm font-medium ${stepLabel(Math.floor(currentStep) === 2)}`}
                        >
                            Paso 2
                        </div>
                        <div
                            className={`rounded-md border px-4 py-2 text-sm font-medium ${stepLabel(currentStep === 3)}`}
                        >
                            Paso 3
                        </div>
                    </div>
                </div>
            )}

            {(!currentStep || currentStep === 1) && <GeneralForm contactGeneral={contactGeneral} />}

            {contactGeneral && currentStep === 2 && (
                <CompanyForm
                    contactGeneralId={contactGeneral.id}
                    contactCompany={contactGeneral.company ?? undefined}
                    onBack={() => backStep(1)}
                />
            )}

            {contactGeneral && currentStep === 2.5 && (
                <PersonForm
                    contactGeneralId={contactGeneral.id}
                    contactPerson={contactGeneral.person ?? undefined}
                    onBack={() => backStep(1)}
                />
            )}

            {contactGeneral && currentStep === 3 && (
                <DetailForm
                    contactGeneralId={contactGeneral.id}
                    contactDetail={contactGeneral.detail ?? undefined}
                    onBack={() => backStep(2)}
                />
            )}

            {contactGeneral && currentStep === 4 && (
                <div className="mx-auto max-w-2xl rounded-xl border border-emerald-200 bg-emerald-50 px-6 py-10 text-center dark:border-emerald-900 dark:bg-emerald-950">
                    <p className="text-2xl font-semibold text-emerald-800 dark:text-emerald-200">Listo</p>
                    <p className="mt-2 text-sm text-emerald-700 dark:text-emerald-300">Gracias por tu envío.</p>
                </div>
            )}
        </AppLayout>
    );
}
