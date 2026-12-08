import { Component, inject } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { ThemeService } from '@erkek/shared';

@Component({
  selector: 'adm-root',
  imports: [RouterOutlet],
  template: `<router-outlet />`,
})
export class App {
  // Same display theme as the site (light / dim / lights out, accent colour).
  protected readonly theme = inject(ThemeService);
}
