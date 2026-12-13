SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE SCHEMA projects;
CREATE SCHEMA activity;

CREATE TABLE projects.project (
    id text PRIMARY KEY,
    name varchar(120) NOT NULL
);

CREATE TABLE activity.project_creation (
    project_id text PRIMARY KEY
);

GRANT USAGE ON SCHEMA projects, activity TO "${runtimeRole}";
GRANT SELECT, INSERT ON projects.project TO "${runtimeRole}";
GRANT INSERT ON activity.project_creation TO "${runtimeRole}";
