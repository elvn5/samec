import { Component, inject } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { ThemeService } from '@erkek/shared';
import { ConfirmDialog } from 'primeng/confirmdialog';
import { Toast } from 'primeng/toast';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, Toast, ConfirmDialog],
  template: `
    <router-outlet />
    <p-toast position="bottom-center" styleClass="x-toast" />
    <p-confirm-dialog styleClass="x-confirm" [style]="{ width: '320px' }" />
  `,
})
export class App {
  // Applies the saved display theme and accent colour.
  protected readonly theme = inject(ThemeService);
}
