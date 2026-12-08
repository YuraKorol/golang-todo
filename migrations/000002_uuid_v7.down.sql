ALTER TABLE todo.users
  ALTER COLUMN id SET DEFAULT gen_random_uuid();

ALTER TABLE todo.tasks
  ALTER COLUMN id SET DEFAULT gen_random_uuid();
