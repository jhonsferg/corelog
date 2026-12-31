import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import {
  ASSIGNED_TO_ME,
  BasicFilters,
  SearchQueryApiService,
  UNASSIGNED,
  injectMessages,
  type CoreqlValueOption,
  type SuggestField,
} from '@corelog/core';
import { InputText } from 'primeng/inputtext';
import { MultiSelect } from 'primeng/multiselect';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';

import { BASIC_FILTERS_MESSAGES } from './basic-filters.messages';

export interface FilterOptionItem {
  readonly value: string;
  readonly label: string;
}

/** Delay before typed text becomes a filter, in milliseconds. */
export const TEXT_DEBOUNCE_MS = 400;

type ListKey =
  | 'projects'
  | 'types'
  | 'statusCategories'
  | 'assignees'
  | 'reporters'
  | 'labels'
  | 'components'
  | 'fixVersions';
type DateKey = 'createdFrom' | 'createdTo' | 'updatedFrom' | 'updatedTo';

/** Basic filters of the navigator: selectors for the usual fields, a text box and date ranges. */
@Component({
  selector: 'app-basic-filters',
  imports: [FormsModule, InputText, MultiSelect],
  templateUrl: './basic-filters.html',
  styleUrl: './basic-filters.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BasicFiltersPanel {
  private readonly api = inject(SearchQueryApiService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly typed = new Subject<string>();
  private readonly loadedPeople = signal<FilterOptionItem[]>([]);

  protected readonly t = injectMessages(BASIC_FILTERS_MESSAGES);

  readonly filters = input.required<BasicFilters>();
  readonly filtersChange = output<BasicFilters>();

  protected readonly projects = signal<FilterOptionItem[]>([]);
  protected readonly types = signal<FilterOptionItem[]>([]);
  /** "Me" and "Unassigned" first, then the loaded people; the extras follow the language. */
  protected readonly people = computed<FilterOptionItem[]>(() => [
    { value: ASSIGNED_TO_ME, label: this.t().me },
    { value: UNASSIGNED, label: this.t().unassigned },
    ...this.loadedPeople(),
  ]);
  protected readonly labels = signal<FilterOptionItem[]>([]);
  protected readonly components = signal<FilterOptionItem[]>([]);
  protected readonly versions = signal<FilterOptionItem[]>([]);
  protected readonly statusCategories: FilterOptionItem[] = [
    { value: 'todo', label: 'Por hacer' },
    { value: 'in_progress', label: 'En curso' },
    { value: 'done', label: 'Hecho' },
  ];
  protected readonly statusOptions = computed<FilterOptionItem[]>(() => [
    { value: 'todo', label: this.t().statusTodo },
    { value: 'in_progress', label: this.t().statusInProgress },
    { value: 'done', label: this.t().statusDone },
  ]);

  constructor() {
    this.load('project', this.projects, (option) => ({
      value: option.value,
      label: `${option.value} · ${option.label}`,
    }));
    this.load('type', this.types);
    this.load('assignee', this.loadedPeople);
    this.load('labels', this.labels);
    this.load('component', this.components);
    this.load('fixVersion', this.versions);
    this.typed
      .pipe(
        debounceTime(TEXT_DEBOUNCE_MS),
        distinctUntilChanged(),
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe((text) => this.update({ text }));
  }

  /** Editing the list of a field. */
  protected setList(key: ListKey, value: string[] | null): void {
    this.update({ [key]: value ?? [] });
  }

  protected setDate(key: DateKey, value: string): void {
    this.update({ [key]: value });
  }

  protected onText(value: string): void {
    this.typed.next(value);
  }

  protected commitText(value: string): void {
    this.update({ text: value });
  }

  private update(changes: Partial<BasicFilters>): void {
    this.filtersChange.emit({ ...this.filters(), ...changes });
  }

  private load(
    field: SuggestField,
    target: { set(value: FilterOptionItem[]): void },
    render: (option: CoreqlValueOption) => FilterOptionItem = (option) => ({
      value: option.value,
      label: option.label,
    }),
  ): void {
    this.api
      .values(field, '', 25)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (result) => target.set(result.values.map(render)),
        error: () => target.set([]),
      });
  }
}
