import { defineMessages } from '@corelog/core';

export const API_TOKENS_MESSAGES = defineMessages(
  {
    title: 'Tokens de acceso personales',
    description:
      'Permiten que un programa o script use CoreLog en tu nombre, sin tu contraseña.',
    create: 'Crear token',
    notice: (active: number) =>
      'Un token actúa como tú y tiene tus mismos permisos, limitados por el alcance que elijas. ' +
      'No pasa por la verificación en dos pasos, así que trátalo como una contraseña: no lo ' +
      'compartas ni lo guardes en el código. Solo puedes crear o revocar tokens con una sesión ' +
      `iniciada; un token no puede gestionar otros tokens. Tienes ${active} de 20 tokens activos.`,
    showRevoked: 'Mostrar tokens revocados',
    loadError: 'No se pudieron cargar tus tokens.',
    emptyTitle: 'Aún no tienes tokens',
    emptyDescription:
      'Crea uno cuando necesites conectar una herramienta externa a tu cuenta.',
    startsWith: 'Empieza por ',
    created: 'Creado',
    lastUsed: 'Último uso',
    never: 'Nunca',
    revokedAt: 'Revocado',
    expires: 'Caduca',
    noExpiry: 'No caduca',
    revoke: 'Revocar',
    revokeLabel: (name: string) => 'Revocar el token ' + name,
    createdHeading: 'Token creado',
    createHeading: 'Crear token de acceso',
    createSubtitle: 'Elige qué podrá hacer y cuándo dejará de funcionar.',
    secretLabel: 'Tu token',
    secretWarning:
      'No volverás a ver este token. Cópialo ahora: si lo pierdes tendrás que crear otro.',
    secretConfirm: 'Ya lo copié',
    name: 'Nombre',
    namePlaceholder: 'Por ejemplo: Integración con CI',
    scopeLegend: 'Qué podrá hacer',
    readOnlyHint: 'Puede consultar proyectos, incidencias y reportes, pero no cambiar nada.',
    readWriteHint:
      'Además puede crear y modificar incidencias, comentarios y otros datos que tú puedas cambiar.',
    expiresLabel: 'Caduca el',
    optional: '(opcional)',
    expiresHint: 'Sin fecha, el token funciona hasta que lo revoques.',
    cancel: 'Cancelar',
    revokeTitle: (name: string) => '¿Revocar «' + name + '»?',
    revokeDescription:
      'Cualquier programa que use este token dejará de funcionar de inmediato. No se puede deshacer.',
    revokeConfirm: 'Revocar token',
    revoked: (name: string) => 'El token «' + name + '» quedó revocado.',
    states: { active: 'Activo', expired: 'Caducado', revoked: 'Revocado' },
    scopes: {
      read: 'Solo lectura',
      write: 'Lectura y escritura',
      admin: 'Administración',
    },
  },
  {
    title: 'Personal access tokens',
    description:
      'They let a program or script use CoreLog on your behalf, without your password.',
    create: 'Create token',
    notice: (active: number) =>
      'A token acts as you and has your same permissions, limited by the scope you choose. ' +
      'It does not go through two-step verification, so treat it like a password: do not share ' +
      'it or keep it in code. You can only create or revoke tokens with a signed-in session; ' +
      `a token cannot manage other tokens. You have ${active} of 20 active tokens.`,
    showRevoked: 'Show revoked tokens',
    loadError: 'Your tokens could not be loaded.',
    emptyTitle: "You don't have any tokens yet",
    emptyDescription: 'Create one when you need to connect an external tool to your account.',
    startsWith: 'Starts with ',
    created: 'Created',
    lastUsed: 'Last used',
    never: 'Never',
    revokedAt: 'Revoked',
    expires: 'Expires',
    noExpiry: 'Never expires',
    revoke: 'Revoke',
    revokeLabel: (name: string) => 'Revoke the token ' + name,
    createdHeading: 'Token created',
    createHeading: 'Create access token',
    createSubtitle: 'Choose what it can do and when it will stop working.',
    secretLabel: 'Your token',
    secretWarning:
      'You will not see this token again. Copy it now: if you lose it you will need to create another one.',
    secretConfirm: 'I copied it',
    name: 'Name',
    namePlaceholder: 'For example: CI integration',
    scopeLegend: 'What it can do',
    readOnlyHint: 'It can view projects, issues and reports, but it cannot change anything.',
    readWriteHint:
      'It can also create and edit issues, comments and other data that you are allowed to change.',
    expiresLabel: 'Expires on',
    optional: '(optional)',
    expiresHint: 'Without a date, the token works until you revoke it.',
    cancel: 'Cancel',
    revokeTitle: (name: string) => 'Revoke «' + name + '»?',
    revokeDescription:
      'Any program that uses this token will stop working immediately. This cannot be undone.',
    revokeConfirm: 'Revoke token',
    revoked: (name: string) => 'The token «' + name + '» was revoked.',
    states: { active: 'Active', expired: 'Expired', revoked: 'Revoked' },
    scopes: {
      read: 'Read only',
      write: 'Read and write',
      admin: 'Administration',
    },
  },
);
