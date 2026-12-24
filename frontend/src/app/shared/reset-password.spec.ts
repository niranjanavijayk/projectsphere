// TEST: checks reset password

import { STRONG } from './reset-password';

describe('temporary password rule', () => {
  it('accepts a strong password', () => expect(STRONG.test('N3w!Passw0rd')).toBe(true));
  it('rejects weak passwords', () => {
    for (const p of ['short1!', 'alllowercase1!', 'NoNumber!!', 'NoSymbol123']) expect(STRONG.test(p)).toBe(false);
  });
});
