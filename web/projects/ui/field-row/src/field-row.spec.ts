import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { FieldControl, FieldRow } from './field-row';

@Component({
  imports: [FieldRow, FieldControl],
  template: `
    <app-field-row label="Name">
      <input appFieldControl type="text" />
    </app-field-row>
    <app-field-row label="Key" [required]="true">
      <input appFieldControl type="text" />
    </app-field-row>
    <app-field-row label="Description">
      <input appFieldControl type="text" />
    </app-field-row>
    <app-field-row label="Project key" [helper]="helper()" [error]="error()">
      <input appFieldControl type="text" />
    </app-field-row>
    <app-field-row label="Status">
      <span>Active</span>
    </app-field-row>
    <app-field-row label="A" [variant]="variant()">x</app-field-row>
  `,
})
class FieldRowHost {
  readonly helper = signal<string | undefined>(undefined);
  readonly error = signal<string | undefined>(undefined);
  readonly variant = signal<'stacked' | 'inline'>('stacked');
}

function create(): {
  fixture: ReturnType<typeof TestBed.createComponent<FieldRowHost>>;
  el: HTMLElement;
} {
  TestBed.configureTestingModule({ imports: [FieldRowHost] });
  const fixture = TestBed.createComponent(FieldRowHost);
  fixture.detectChanges();
  return { fixture, el: fixture.nativeElement as HTMLElement };
}

function inputFor(el: HTMLElement, label: string): HTMLInputElement {
  const labelEl = Array.from(el.querySelectorAll('label')).find((l) =>
    l.textContent?.trim().startsWith(label),
  );
  return el.querySelector(`#${labelEl?.getAttribute('for')}`) as HTMLInputElement;
}

describe('FieldRow', () => {
  it('associates the label with the control', () => {
    const { el } = create();
    expect(inputFor(el, 'Name')).not.toBeNull();
  });

  it('marks required fields with aria-required and a spoken "(required)" hint', () => {
    const { el } = create();
    const input = inputFor(el, 'Key');
    expect(input.getAttribute('aria-required')).toBe('true');
    expect(el.textContent).toContain('(required)');
  });

  it('does not set aria-required on optional fields', () => {
    const { el } = create();
    expect(inputFor(el, 'Description').hasAttribute('aria-required')).toBe(false);
  });

  it('links helper text to the control through aria-describedby', () => {
    const { fixture, el } = create();
    fixture.componentInstance.helper.set('Three capital letters');
    fixture.detectChanges();
    const input = inputFor(el, 'Project key');
    const described = document.getElementById(input.getAttribute('aria-describedby') ?? '');
    expect(described?.textContent).toBe('Three capital letters');
  });

  it('shows the error instead of the helper and marks the control invalid', () => {
    const { fixture, el } = create();
    fixture.componentInstance.helper.set('Three capital letters');
    fixture.componentInstance.error.set('The key already exists');
    fixture.detectChanges();
    const input = inputFor(el, 'Project key');
    expect(input.getAttribute('aria-invalid')).toBe('true');
    const described = document.getElementById(input.getAttribute('aria-describedby') ?? '');
    expect(described?.textContent).toBe('The key already exists');
    expect(el.textContent).not.toContain('Three capital letters');
  });

  it('accepts a plain node as control, without injected attributes', () => {
    const { el } = create();
    expect(el.textContent).toContain('Active');
  });

  it('exposes the variant as data-variant (stacked by default, inline for detail panels)', () => {
    const { fixture, el } = create();
    const row = () => el.querySelectorAll('[data-variant]')[5];
    expect(row()?.getAttribute('data-variant')).toBe('stacked');
    fixture.componentInstance.variant.set('inline');
    fixture.detectChanges();
    expect(row()?.getAttribute('data-variant')).toBe('inline');
  });
});

@Component({
  imports: [FieldRow, FieldControl, ReactiveFormsModule],
  template: `
    <app-field-row
      label="Title"
      [control]="title"
      [messages]="{ minlength: 'The title is too short' }"
      [submitted]="submitted()"
    >
      <input appFieldControl type="text" [formControl]="title" />
    </app-field-row>
    <app-field-row label="Locked" disabledReason="Only an administrator can change it">
      <input appFieldControl type="text" disabled />
    </app-field-row>
    <app-field-row label="Notes" [optional]="true">
      <input appFieldControl type="text" />
    </app-field-row>
  `,
})
class FieldRowControlHost {
  readonly title = new FormControl('', [Validators.minLength(3)]);
  readonly submitted = signal(false);
}

describe('FieldRow error timing', () => {
  function setup() {
    TestBed.configureTestingModule({ imports: [FieldRowControlHost] });
    const fixture = TestBed.createComponent(FieldRowControlHost);
    fixture.detectChanges();
    return { fixture, el: fixture.nativeElement as HTMLElement };
  }

  it('shows no error on an empty untouched field', () => {
    const { el } = setup();
    expect(el.textContent).not.toContain('too short');
    expect(inputFor(el, 'Title').hasAttribute('aria-invalid')).toBe(false);
  });

  it('shows the error with an icon once the field was edited and touched', () => {
    const { fixture, el } = setup();
    const host = fixture.componentInstance;
    host.title.setValue('ab');
    host.title.markAsDirty();
    fixture.detectChanges();
    expect(el.textContent).toContain('The title is too short');
    expect(el.querySelector('.field-row__text--error .pi-exclamation-circle')).not.toBeNull();
    expect(inputFor(el, 'Title').getAttribute('aria-invalid')).toBe('true');
  });

  it('shows the error of an untouched invalid field after submit', () => {
    const { fixture, el } = setup();
    fixture.componentInstance.title.setValue('ab');
    fixture.detectChanges();
    expect(el.textContent).not.toContain('too short');
    fixture.componentInstance.submitted.set(true);
    fixture.detectChanges();
    expect(el.textContent).toContain('The title is too short');
  });

  it('explains why a control is disabled and links it through aria-describedby', () => {
    const { el } = setup();
    const input = inputFor(el, 'Locked');
    const described = document.getElementById(input.getAttribute('aria-describedby') ?? '');
    expect(described?.textContent).toContain('Only an administrator can change it');
    expect(described?.querySelector('.pi-lock')).not.toBeNull();
  });

  it('marks optional fields with a muted hint', () => {
    const { el } = setup();
    expect(el.querySelector('.field-row__optional')?.textContent).toContain('(optional)');
  });
});
