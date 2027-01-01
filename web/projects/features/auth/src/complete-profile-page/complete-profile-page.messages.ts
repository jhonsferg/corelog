import { defineMessages } from '@corelog/core';

export const COMPLETE_PROFILE_MESSAGES = defineMessages(
  {
    title: 'Completa tu perfil',
    subtitle: 'Casi listo. Revisa tus datos para crear la cuenta.',
    loading: 'Cargando tus datos…',
    loadFailed:
      'No encontramos los datos de tu inicio de sesión con el proveedor. Vuelve a empezar desde el inicio de sesión.',
    backToSignIn: 'Volver al inicio de sesión',
    signedInAs: (email: string) => `Tu cuenta se creará con el correo ${email}.`,
    firstName: 'Nombres',
    lastName: 'Apellidos',
    phone: 'Teléfono',
    phoneOptional: 'Opcional. Sirve para avisos por SMS.',
    firstNameRequired: 'Escribe tus nombres',
    lastNameRequired: 'Escribe tus apellidos',
    nameHint: 'Usa solo letras, espacios, guiones y apóstrofes',
    maxLength: (max: number) => `Máximo ${max} caracteres`,
    phoneInvalid: 'El teléfono no es válido para el país elegido',
    consentsFailed: 'Acepta los documentos obligatorios para crear la cuenta.',
    submit: 'Crear cuenta',
  },
  {
    title: 'Complete your profile',
    subtitle: 'Almost there. Check your details to create the account.',
    loading: 'Loading your details…',
    loadFailed:
      'We could not find the details of your provider sign-in. Start again from the sign-in page.',
    backToSignIn: 'Back to sign in',
    signedInAs: (email: string) => `Your account will be created with the email ${email}.`,
    firstName: 'First names',
    lastName: 'Last names',
    phone: 'Phone',
    phoneOptional: 'Optional. Used for SMS notices.',
    firstNameRequired: 'Write your first names',
    lastNameRequired: 'Write your last names',
    nameHint: 'Use only letters, spaces, hyphens and apostrophes',
    maxLength: (max: number) => `Maximum ${max} characters`,
    phoneInvalid: 'The phone number is not valid for the chosen country',
    consentsFailed: 'Accept the required documents to create the account.',
    submit: 'Create account',
  },
);
