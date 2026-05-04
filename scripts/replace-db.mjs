import fs from 'fs';
import path from 'path';

const dir = 'services/api/internal/platform';
const files = fs.readdirSync(dir).filter(f => f.endsWith('.go') && f !== 'app.go' && f !== 'schema.go' && f !== 'errors.go');

for (const file of files) {
    const fp = path.join(dir, file);
    let content = fs.readFileSync(fp, 'utf8');

    // Replace a.db patterns with a.q(ctx) patterns
    // We must be careful with order to avoid double-replacing

    // BeginTx
    content = content.replace(/a\.db\.BeginTx\(r\.Context\(\),/g, 'a.q(r.Context()).BeginTx(r.Context(),');
    content = content.replace(/a\.db\.BeginTx\(ctx,/g, 'a.q(ctx).BeginTx(ctx,');

    // QueryContext
    content = content.replace(/a\.db\.QueryContext\(r\.Context\(\),/g, 'a.q(r.Context()).QueryContext(r.Context(),');
    content = content.replace(/a\.db\.QueryContext\(ctx,/g, 'a.q(ctx).QueryContext(ctx,');

    // QueryRowContext
    content = content.replace(/a\.db\.QueryRowContext\(r\.Context\(\),/g, 'a.q(r.Context()).QueryRowContext(r.Context(),');
    content = content.replace(/a\.db\.QueryRowContext\(ctx,/g, 'a.q(ctx).QueryRowContext(ctx,');

    // ExecContext
    content = content.replace(/a\.db\.ExecContext\(r\.Context\(\),/g, 'a.q(r.Context()).ExecContext(r.Context(),');
    content = content.replace(/a\.db\.ExecContext\(ctx,/g, 'a.q(ctx).ExecContext(ctx,');

    fs.writeFileSync(fp, content);
    console.log('Updated', file);
}

console.log('Done replacing a.db patterns');
