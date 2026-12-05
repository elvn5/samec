// Domain types come from the OpenAPI contract (api.gen.ts, regenerate with `npm run gen:api`).
import type { components } from './api.gen';

type Schemas = components['schemas'];

export type User = Schemas['User'];
export type AuthResponse = Schemas['AuthResponse'];
export type Session = Schemas['Session'];
export type Note = Schemas['Note'];
export type NoteRequest = Schemas['NoteRequest'];
export type TelegramLink = Schemas['TelegramLink'];
export type Stats = Schemas['Stats'];
export type AdminColumn = Schemas['AdminColumn'];
export type AdminTable = Schemas['AdminTable'];
export type Row = Schemas['Row'];
export type RowsPage = Schemas['RowsPage'];
export type ApiError = Schemas['Error'];

export type { components, paths } from './api.gen';
