import { defineMessages } from '@corelog/core';

export const INVITE_ACCEPT_MESSAGES = defineMessages(
  {
    loadFailed: 'No se pudo cargar la invitación.',
    invalidLink: 'Este enlace no es válido.',
    unusable: {
      accepted:
        'Esta invitación ya se ha utilizado. Si ya eres miembro, entra desde tu organización.',
      revoked: 'Esta invitación fue revocada. Pide a un administrador que te envíe una nueva.',
      expired: 'La invitación ha caducado. Pide a un administrador un enlace nuevo.',
      other: 'Esta invitación no está disponible.',
    },
    invitedBy: (inviter: string, organization: string, role: string) =>
      `${inviter} te invita a unirte a ${organization} como ${role}.`,
    invited: (organization: string, role: string) =>
      `Se te invita a unirte a ${organization} como ${role}.`,
    heading: 'Invitación',
    headingOf: (organization: string) => `Invitación a ${organization}`,
    unavailable: 'Invitación no disponible',
    noLongerAccepted: 'Esta invitación ya no se puede aceptar.',
    checking: 'Comprobando la invitación...',
    checkingLabel: 'Comprobando la invitación',
    couldNotOpen: 'No pudimos abrir esta invitación.',
    joined: (organization: string) => `Te has unido a ${organization}`,
    role: 'Rol',
    roles: { owner: 'Propietario', admin: 'Administrador', member: 'Miembro', guest: 'Invitado' },
    invitedEmail: 'Correo invitado',
    signIn: 'Iniciar sesión',
    goHome: 'Ir al inicio',
    signInHint: (email: string) =>
      `Inicia sesión o crea una cuenta con ${email} para aceptar la invitación.`,
    createAccount: 'Crear cuenta',
    alreadyMember: (organization: string) =>
      `Ya eres miembro de ${organization}. Entra a tu espacio de trabajo.`,
    goToWorkspace: 'Ir al espacio de trabajo',
    wrongAccount: (email: string, signedInAs: string) =>
      `Esta invitación es para ${email}, pero has iniciado sesión como ${signedInAs}.`,
    switchToAccept: 'Cambia de cuenta para aceptarla.',
    accept: 'Aceptar invitación',
    switchAccount: 'Cambiar de cuenta',
    retry: 'Reintentar',
    checkConnection: 'Revisa tu conexión e inténtalo de nuevo.',
    invalidHint:
      'Puede que el enlace esté incompleto o que la invitación ya no exista. Pide a un administrador que te envíe una invitación nueva.',
  },
  {
    loadFailed: 'The invitation could not be loaded.',
    invalidLink: 'This link is not valid.',
    unusable: {
      accepted:
        'This invitation was already used. If you are already a member, sign in from your organization.',
      revoked: 'This invitation was revoked. Ask an administrator to send you a new one.',
      expired: 'The invitation has expired. Ask an administrator for a new link.',
      other: 'This invitation is not available.',
    },
    invitedBy: (inviter: string, organization: string, role: string) =>
      `${inviter} invited you to join ${organization} as ${role}.`,
    invited: (organization: string, role: string) =>
      `You are invited to join ${organization} as ${role}.`,
    heading: 'Invitation',
    headingOf: (organization: string) => `Invitation to ${organization}`,
    unavailable: 'Invitation not available',
    noLongerAccepted: 'This invitation can no longer be accepted.',
    checking: 'Checking the invitation...',
    checkingLabel: 'Checking the invitation',
    couldNotOpen: 'We could not open this invitation.',
    joined: (organization: string) => `You joined ${organization}`,
    role: 'Role',
    roles: { owner: 'Owner', admin: 'Administrator', member: 'Member', guest: 'Guest' },
    invitedEmail: 'Invited email',
    signIn: 'Sign in',
    goHome: 'Go to home',
    signInHint: (email: string) =>
      `Sign in or create an account with ${email} to accept the invitation.`,
    createAccount: 'Create account',
    alreadyMember: (organization: string) =>
      `You are already a member of ${organization}. Enter your workspace.`,
    goToWorkspace: 'Go to workspace',
    wrongAccount: (email: string, signedInAs: string) =>
      `This invitation is for ${email}, but you are signed in as ${signedInAs}.`,
    switchToAccept: 'Switch accounts to accept it.',
    accept: 'Accept invitation',
    switchAccount: 'Switch account',
    retry: 'Retry',
    checkConnection: 'Check your connection and try again.',
    invalidHint:
      'The link may be incomplete or the invitation may no longer exist. Ask an administrator to send you a new invitation.',
  },
);
