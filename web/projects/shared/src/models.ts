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
export type UserRef = Schemas['UserRef'];
export type UserSummary = Schemas['UserSummary'];
export type UserPage = Schemas['UserPage'];
export type Profile = Schemas['Profile'];
export type Post = Schemas['Post'];
export type PostDetail = Schemas['PostDetail'];
export type FeedItem = Schemas['FeedItem'];
export type FeedPage = Schemas['FeedPage'];
export type Trend = Schemas['Trend'];
export type Notification = Schemas['Notification'];
export type NotificationPage = Schemas['NotificationPage'];
export type UpdateMeRequest = Schemas['UpdateMeRequest'];

export type { components, paths } from './api.gen';
