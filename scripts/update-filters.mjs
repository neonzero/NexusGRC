import fs from 'fs';

const files = ['services/api/internal/platform/handlers.go', 'services/api/internal/platform/mvp_handlers.go'];

for (const file of files) {
    let content = fs.readFileSync(file, 'utf8');
    
    // Add deleted_at filter to UPDATE queries for risks, controls, obligations
    content = content.replace(/update risks set ([^']+) where tenant_id=\$1 and id=\$2/g, "update risks set $1 where tenant_id=$1 and id=$2 and deleted_at is null");
    content = content.replace(/update controls set ([^']+) where tenant_id=\$1 and id=\$2/g, "update controls set $1 where tenant_id=$1 and id=$2 and deleted_at is null");
    content = content.replace(/update obligations set ([^']+) where tenant_id=\$1 and id=\$2/g, "update obligations set $1 where tenant_id=$1 and id=$2 and deleted_at is null");
    
    // Special cases for subqueries
    content = content.replace(/from risks where tenant_id=\$1 and id in/g, "from risks where tenant_id=$1 and deleted_at is null and id in");
    content = content.replace(/from controls where tenant_id=\$1 and id in/g, "from controls where tenant_id=$1 and deleted_at is null and id in");
    content = content.replace(/from obligations where tenant_id=\$1 and id in/g, "from obligations where tenant_id=$1 and deleted_at is null and id in");
    
    fs.writeFileSync(file, content);
    console.log('Updated UPDATE filters in', file);
}
