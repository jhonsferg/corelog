import { defineMessages } from '@corelog/core';

export const ORG_DANGER_ZONE_MESSAGES = defineMessages(
  {
    sectionTitle: 'Zona de peligro',
    sectionDescription: 'Estas acciones afectan a toda la organización.',
    leaveTitle: 'Salir de la organización',
    leaveHint:
      'Perderás el acceso a sus proyectos y equipos. No puedes salir si eres el último propietario.',
    leaveButton: 'Salir de la organización',
    transferTitle: 'Transferir la propiedad',
    transferHint: 'El miembro elegido pasa a ser propietario y tú pasas a ser administrador.',
    newOwnerAria: 'Nuevo propietario',
    pickMember: 'Elige un miembro',
    noOtherMembers: 'No hay otros miembros',
    transferButton: 'Transferir propiedad',
    deleteTitle: 'Eliminar la organización',
    deleteHint:
      'Los proyectos, equipos e incidencias dejan de estar disponibles. El identificador queda reservado.',
    deleteButton: 'Eliminar organización',
    ownerOnly: 'Solo el propietario puede transferir la propiedad o eliminar la organización.',
    leaveConfirmTitle: '¿Salir de la organización?',
    leaveConfirmDescription: (name: string) => `Perderás el acceso a ${name}.`,
    leaveConfirm: 'Salir',
    transferConfirmTitle: 'Transferir la propiedad',
    transferConfirmDescription: (name: string) =>
      `${name} será el nuevo propietario y tú pasarás a ser administrador.`,
    transferConfirm: 'Transferir',
    deleteConfirmTitle: 'Eliminar la organización',
    deleteConfirmDescription:
      'Esta acción no se puede deshacer. Escribe el identificador de la organización para confirmar.',
    leaveLastOwner:
      'No puedes salir: eres el último propietario. Transfiere la propiedad antes de salir.',
    leaveFallback: 'No se pudo salir de la organización.',
    leftOrganization: (name: string) => `Has salido de ${name}`,
    transferFallback: 'No se pudo transferir la propiedad.',
    transferred: (name: string) =>
      `Propiedad transferida a ${name}. Ahora eres administrador.`,
    deleteFallback: 'No se pudo eliminar la organización.',
    deleted: 'Organización eliminada',
  },
  {
    sectionTitle: 'Danger zone',
    sectionDescription: 'These actions affect the whole organization.',
    leaveTitle: 'Leave the organization',
    leaveHint:
      'You will lose access to its projects and teams. You cannot leave if you are the last owner.',
    leaveButton: 'Leave the organization',
    transferTitle: 'Transfer ownership',
    transferHint: 'The chosen member becomes the owner and you become an administrator.',
    newOwnerAria: 'New owner',
    pickMember: 'Choose a member',
    noOtherMembers: 'There are no other members',
    transferButton: 'Transfer ownership',
    deleteTitle: 'Delete the organization',
    deleteHint:
      'Projects, teams and issues stop being available. The identifier stays reserved.',
    deleteButton: 'Delete organization',
    ownerOnly: 'Only the owner can transfer ownership or delete the organization.',
    leaveConfirmTitle: 'Leave the organization?',
    leaveConfirmDescription: (name: string) => `You will lose access to ${name}.`,
    leaveConfirm: 'Leave',
    transferConfirmTitle: 'Transfer ownership',
    transferConfirmDescription: (name: string) =>
      `${name} will become the new owner and you will become an administrator.`,
    transferConfirm: 'Transfer',
    deleteConfirmTitle: 'Delete the organization',
    deleteConfirmDescription:
      'This action cannot be undone. Type the organization identifier to confirm.',
    leaveLastOwner:
      'You cannot leave: you are the last owner. Transfer ownership before leaving.',
    leaveFallback: 'You could not leave the organization.',
    leftOrganization: (name: string) => `You have left ${name}`,
    transferFallback: 'Ownership could not be transferred.',
    transferred: (name: string) =>
      `Ownership transferred to ${name}. You are now an administrator.`,
    deleteFallback: 'The organization could not be deleted.',
    deleted: 'Organization deleted',
  },
);
