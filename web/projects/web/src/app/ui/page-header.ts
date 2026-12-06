import { Location } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, input } from '@angular/core';

/** Sticky, translucent column header: optional back arrow, title, subtitle and projected tabs. */
@Component({
  selector: 'app-page-header',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <header class="page-header">
      <div class="page-header-row">
        @if (back()) {
          <button type="button" class="icon-btn" aria-label="Back" (click)="goBack()">
            <i class="pi pi-arrow-left"></i>
          </button>
        }
        <div class="grow">
          <h2>{{ title() }}</h2>
          @if (subtitle()) {
            <div class="page-header-sub">{{ subtitle() }}</div>
          }
        </div>
        <ng-content select="[actions]" />
      </div>
      <ng-content />
    </header>
  `,
})
export class PageHeader {
  private readonly location = inject(Location);
  readonly title = input('');
  readonly subtitle = input('');
  readonly back = input(false);

  protected goBack(): void {
    if (history.length > 1) this.location.back();
    else window.location.assign('/home');
  }
}
