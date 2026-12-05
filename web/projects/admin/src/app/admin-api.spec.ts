import { AdminColumn } from '@samec/shared';
import { formatCell, inputKind, toApiValue } from './admin-api';

const col = (type: string, extra: Partial<AdminColumn> = {}): AdminColumn => ({
  name: 'c',
  type,
  nullable: false,
  hasDefault: false,
  primaryKey: false,
  hidden: false,
  readOnly: false,
  ...extra,
});

describe('admin helpers', () => {
  it('picks an input kind from the Postgres type', () => {
    expect(inputKind(col('boolean'))).toBe('checkbox');
    expect(inputKind(col('bigint'))).toBe('number');
    expect(inputKind(col('numeric(10,2)'))).toBe('number');
    expect(inputKind(col('timestamp with time zone'))).toBe('datetime');
    expect(inputKind(col('jsonb'))).toBe('json');
    expect(inputKind(col('text[]'))).toBe('json');
    expect(inputKind(col('text'))).toBe('textarea');
    expect(inputKind(col('character varying(255)'))).toBe('text');
    expect(inputKind(col('user_role', { enumValues: ['user', 'admin'] }))).toBe('enum');
  });

  it('converts form values for the API', () => {
    expect(toApiValue(col('boolean'), 'on')).toBe(true);
    expect(toApiValue(col('text', { nullable: true }), '')).toBeNull();
    expect(toApiValue(col('text'), '')).toBe('');
    expect(toApiValue(col('bigint'), 42)).toBe('42');
  });

  it('formats cells', () => {
    expect(formatCell(null)).toBe('NULL');
    expect(formatCell({ a: 1 })).toBe('{"a":1}');
    expect(formatCell(5)).toBe('5');
  });
});
