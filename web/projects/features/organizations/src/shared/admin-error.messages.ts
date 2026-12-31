import { defineMessages } from '@corelog/core';

/** Message per stable API error code of the organization admin screens. */
export const ADMIN_ERROR_MESSAGES = defineMessages(
  {
    'org.last_owner':
      'Es el último propietario de la organización. Transfiere la propiedad a otro miembro antes de continuar.',
    'org.forbidden': 'No tienes permiso para realizar esta acción.',
    'org.self_role_change': 'No puedes cambiar tu propio rol.',
    'org.cannot_remove_owner': 'Solo un propietario puede quitar a otro propietario.',
    'org.member_not_found': 'Esa persona ya no es miembro de la organización.',
    'org.role_invalid': 'El rol elegido no es válido.',
    'org.transfer_self': 'No puedes transferirte la propiedad a ti mismo.',
    'org.confirmation_mismatch':
      'El texto escrito no coincide con el identificador de la organización.',
    'org.already_member': 'Esa persona ya es miembro de la organización.',
    'org.invitation_exists': 'Ya hay una invitación pendiente para ese correo.',
    'org.invitation_not_found': 'La invitación ya no existe.',
    'org.invitation_used': 'La invitación ya fue aceptada.',
    'org.invitation_revoked': 'La invitación ya fue revocada.',
    'org.logo_too_large': 'La imagen supera el tamaño máximo de 2 MB.',
    'org.logo_invalid': 'El archivo no es una imagen PNG, JPEG o WebP válida.',
  },
  {
    'org.last_owner':
      'This is the last owner of the organization. Transfer ownership to another member before continuing.',
    'org.forbidden': 'You do not have permission to do this.',
    'org.self_role_change': 'You cannot change your own role.',
    'org.cannot_remove_owner': 'Only an owner can remove another owner.',
    'org.member_not_found': 'That person is no longer a member of the organization.',
    'org.role_invalid': 'The chosen role is not valid.',
    'org.transfer_self': 'You cannot transfer ownership to yourself.',
    'org.confirmation_mismatch': 'The text entered does not match the organization identifier.',
    'org.already_member': 'That person is already a member of the organization.',
    'org.invitation_exists': 'There is already a pending invitation for that email.',
    'org.invitation_not_found': 'The invitation no longer exists.',
    'org.invitation_used': 'The invitation has already been accepted.',
    'org.invitation_revoked': 'The invitation has already been revoked.',
    'org.logo_too_large': 'The image exceeds the maximum size of 2 MB.',
    'org.logo_invalid': 'The file is not a valid PNG, JPEG or WebP image.',
  },
);

/** Texts of the admin errors in one language, keyed by API code. */
export type AdminErrorTexts = (typeof ADMIN_ERROR_MESSAGES)['es'];
