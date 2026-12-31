import { defineMessages } from '@corelog/core';

export const TWO_FACTOR_SECTION_MESSAGES = defineMessages(
  {
    title: 'Verificación en dos pasos',
    description:
      'Pide un código de tu aplicación de autenticación además de la contraseña ' +
      'al iniciar sesión.',
    statusLabel: 'Estado',
    enabled: 'Activada',
    disabled: 'Desactivada',
    enabledPrefix: 'Activada el',
    remaining: (count: number) => `Te quedan ${count} códigos de recuperación sin usar.`,
    datePattern: 'dd/MM/yyyy',
    protectHint:
      'Protege tu cuenta aunque alguien conozca tu contraseña. ' +
      'Necesitas una aplicación como Google Authenticator, Authy o 1Password.',
    regenerate: 'Generar códigos nuevos',
    disable: 'Desactivar',
    enable: 'Activar',
    loading: 'Cargando...',
    enrollTitle: 'Activar la verificación en dos pasos',
    enrollSubtitle: 'Escanea el código con tu aplicación y escribe el código que te muestra.',
    qrLabel:
      'Código QR para añadir CoreLog a tu aplicación de autenticación. ' +
      'Si no puedes escanearlo, usa la clave escrita junto a él.',
    manualHint: '¿No puedes escanear? Escribe esta clave en tu aplicación:',
    copyKey: 'Copiar clave',
    sixDigitCode: 'Código de 6 dígitos',
    preparingKey: 'Preparando la clave...',
    cancel: 'Cancelar',
    confirmEnroll: 'Activar',
    codesTitle: 'Guarda tus códigos de recuperación',
    codesSubtitle:
      'Los necesitarás si pierdes tu teléfono. ' +
      'Cada código sirve una sola vez y no volverás a verlos.',
    copy: 'Copiar',
    download: 'Descargar',
    savedAck: 'Ya guardé mis códigos en un lugar seguro',
    done: 'Listo',
    regenTitle: 'Generar códigos nuevos',
    regenSubtitle:
      'Los códigos anteriores dejarán de funcionar. ' +
      'Confirma con tu contraseña y un código de tu aplicación.',
    currentPassword: 'Contraseña actual',
    generate: 'Generar',
    disableTitle: 'Desactivar la verificación en dos pasos',
    disableSubtitle: 'Tu cuenta quedará protegida solo por la contraseña.',
    recoveryCode: 'Código de recuperación',
    useAppCode: 'Usar el código de mi aplicación',
    useRecoveryCode: 'Usar un código de recuperación',
    enabledToast: 'Verificación en dos pasos activada',
    disabledToast: 'Verificación en dos pasos desactivada',
    copyFailed: 'No se pudo copiar. Descarga el archivo o anótalos a mano.',
    keyCopied: 'Clave copiada',
    keyCopyFailed: 'No se pudo copiar la clave',
    codeInvalid: 'El código no es válido o ya se usó. Revísalo e inténtalo de nuevo.',
    passwordInvalid: 'La contraseña no es correcta.',
    fileHeader: 'Códigos de recuperación de CoreLog\nCada código sirve una sola vez.\n\n',
    fileName: 'codigos-de-recuperacion.txt',
  },
  {
    title: 'Two-step verification',
    description:
      'Ask for a code from your authenticator app as well as the password when you sign in.',
    statusLabel: 'Status',
    enabled: 'On',
    disabled: 'Off',
    enabledPrefix: 'Turned on on',
    remaining: (count: number) => `You have ${count} unused recovery codes left.`,
    datePattern: 'MM/dd/yyyy',
    protectHint:
      'Protect your account even if someone knows your password. ' +
      'You need an app such as Google Authenticator, Authy or 1Password.',
    regenerate: 'Generate new codes',
    disable: 'Turn off',
    enable: 'Turn on',
    loading: 'Loading...',
    enrollTitle: 'Turn on two-step verification',
    enrollSubtitle: 'Scan the code with your app and type the code it shows you.',
    qrLabel:
      'QR code to add CoreLog to your authenticator app. ' +
      'If you cannot scan it, use the key written next to it.',
    manualHint: "Can't scan? Type this key in your app:",
    copyKey: 'Copy key',
    sixDigitCode: '6-digit code',
    preparingKey: 'Preparing the key...',
    cancel: 'Cancel',
    confirmEnroll: 'Turn on',
    codesTitle: 'Save your recovery codes',
    codesSubtitle:
      'You will need them if you lose your phone. ' +
      'Each code works only once and you will not see them again.',
    copy: 'Copy',
    download: 'Download',
    savedAck: 'I saved my codes in a safe place',
    done: 'Done',
    regenTitle: 'Generate new codes',
    regenSubtitle:
      'The previous codes will stop working. ' +
      'Confirm with your password and a code from your app.',
    currentPassword: 'Current password',
    generate: 'Generate',
    disableTitle: 'Turn off two-step verification',
    disableSubtitle: 'Your account will be protected by the password only.',
    recoveryCode: 'Recovery code',
    useAppCode: 'Use the code from my app',
    useRecoveryCode: 'Use a recovery code',
    enabledToast: 'Two-step verification turned on',
    disabledToast: 'Two-step verification turned off',
    copyFailed: 'Could not copy. Download the file or write them down by hand.',
    keyCopied: 'Key copied',
    keyCopyFailed: 'The key could not be copied',
    codeInvalid: 'The code is not valid or was already used. Check it and try again.',
    passwordInvalid: 'The password is not correct.',
    fileHeader: 'CoreLog recovery codes\nEach code works only once.\n\n',
    fileName: 'recovery-codes.txt',
  },
);
