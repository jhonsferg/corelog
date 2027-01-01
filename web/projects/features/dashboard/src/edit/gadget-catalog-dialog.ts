import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import {
  GADGET_CATALOG_MESSAGES,
  gadgetCatalogIn,
  GadgetCategory,
  GadgetDefinition,
  GadgetType,
  injectMessages,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { Button } from 'primeng/button';

import { GADGET_CATALOG_DIALOG_MESSAGES } from './gadget-catalog-dialog.messages';

interface CatalogGroup {
  readonly category: GadgetCategory;
  readonly label: string;
  readonly gadgets: readonly GadgetDefinition[];
}

const ORDER: readonly GadgetCategory[] = ['issues', 'charts', 'activity', 'other'];

/** Catalog of the gadgets a dashboard can hold; choosing one asks the owner to configure it. */
@Component({
  selector: 'app-gadget-catalog-dialog',
  imports: [Button, Dialog],
  templateUrl: './gadget-catalog-dialog.html',
  styleUrl: './gadget-catalog-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class GadgetCatalogDialog {
  readonly open = input(false);

  readonly picked = output<GadgetType>();
  readonly closeRequested = output<void>();

  protected readonly t = injectMessages(GADGET_CATALOG_DIALOG_MESSAGES);

  private readonly catalogTexts = injectMessages(GADGET_CATALOG_MESSAGES);
  protected readonly groups = computed<CatalogGroup[]>(() => {
    const texts = this.catalogTexts();
    const catalog = gadgetCatalogIn(texts);
    return ORDER.map((category) => ({
      category,
      label: texts.categories[category],
      gadgets: catalog.filter((gadget) => gadget.category === category),
    })).filter((group) => group.gadgets.length > 0);
  });
}
