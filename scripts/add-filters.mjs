import fs from 'fs';

const file = 'services/api/internal/platform/handlers.go';
let content = fs.readFileSync(file, 'utf8');

// Soft delete + temporal filters for risks
content = content.replace(
  `from risks r left join users u on u.id=r.owner_id\n\t\twhere r.tenant_id=$1 and ($2='Global' or r.region=$2)`,
  `from risks r left join users u on u.id=r.owner_id\n\t\twhere r.tenant_id=$1 and r.deleted_at is null and (r.valid_from is null or r.valid_from <= now()) and (r.valid_to is null or r.valid_to >= now()) and ($2='Global' or r.region=$2)`
);
content = content.replace(
  `from risks r left join users u on u.id=r.owner_id\n\t\twhere r.tenant_id=$1 and r.id=$2 and ($3='Global' or r.region=$3)`,
  `from risks r left join users u on u.id=r.owner_id\n\t\twhere r.tenant_id=$1 and r.id=$2 and r.deleted_at is null and (r.valid_from is null or r.valid_from <= now()) and (r.valid_to is null or r.valid_to >= now()) and ($3='Global' or r.region=$3)`
);
content = content.replace(
  `from risks where tenant_id=$1 and lower(title || ' ' || description) like $2 and ($3='Global' or region=$3)`,
  `from risks where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and lower(title || ' ' || description) like $2 and ($3='Global' or region=$3)`
);
content = content.replace(
  `from risks where tenant_id=$1`,
  `from risks where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now())`
);

// Controls
content = content.replace(
  `from controls c left join users u on u.id=c.owner_id\n\t\twhere c.tenant_id=$1 and ($2='Global' or c.region=$2)`,
  `from controls c left join users u on u.id=c.owner_id\n\t\twhere c.tenant_id=$1 and c.deleted_at is null and (c.valid_from is null or c.valid_from <= now()) and (c.valid_to is null or c.valid_to >= now()) and ($2='Global' or c.region=$2)`
);
content = content.replace(
  `from controls c left join users u on u.id=c.owner_id\n\t\twhere c.tenant_id=$1 and c.id=$2 and ($3='Global' or c.region=$3)`,
  `from controls c left join users u on u.id=c.owner_id\n\t\twhere c.tenant_id=$1 and c.id=$2 and c.deleted_at is null and (c.valid_from is null or c.valid_from <= now()) and (c.valid_to is null or c.valid_to >= now()) and ($3='Global' or c.region=$3)`
);
content = content.replace(
  `from controls where tenant_id=$1 and lower(title || ' ' || description) like $2 and ($3='Global' or region=$3)`,
  `from controls where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and lower(title || ' ' || description) like $2 and ($3='Global' or region=$3)`
);
content = content.replace(
  `from controls where tenant_id=$1 and effectiveness in ('Partially effective','Ineffective','Not tested')`,
  `from controls where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and effectiveness in ('Partially effective','Ineffective','Not tested')`
);

// Obligations
content = content.replace(
  `from obligations o where o.tenant_id=$1 and ($2='Global' or o.region=$2)`,
  `from obligations o where o.tenant_id=$1 and o.deleted_at is null and (o.valid_from is null or o.valid_from <= now()) and (o.valid_to is null or o.valid_to >= now()) and ($2='Global' or o.region=$2)`
);
content = content.replace(
  `from obligations where tenant_id=$1 and coverage='At risk'`,
  `from obligations where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and coverage='At risk'`
);
content = content.replace(
  `from obligations where tenant_id=$1 and lower(title || ' ' || requirement) like $2 and ($3='Global' or region=$3)`,
  `from obligations where tenant_id=$1 and deleted_at is null and (valid_from is null or valid_from <= now()) and (valid_to is null or valid_to >= now()) and lower(title || ' ' || requirement) like $2 and ($3='Global' or region=$3)`
);

fs.writeFileSync(file, content);
console.log('Added soft delete and temporal filters to handlers.go');
