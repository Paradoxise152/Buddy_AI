The errors indicate two things:
1.  **`DROP FOREIGN KEY` failed**: The constraint `fk_asp_device_extras_device_type` does not exist. Based on the table structure you pasted earlier, there is only an *index* (KEY) with that name, not a *foreign key constraint*. This is fine; it means there's nothing to drop.
2.  **`ADD CONSTRAINT` failed**: You have "orphaned" data. There are rows in `asp_device_extras` where `device_type_id` points to an ID that does not exist in the `asp_device_models` table.

# Solution Plan

I will provide a SQL script to help you clean up the data and apply the constraint.

## 1. Diagnostic & Cleanup
We need to find the invalid `device_type_id` values and either update them to a valid ID (if you have a "default" device model) or delete them.

## 2. Apply Constraint
Once the data is clean, the `ADD CONSTRAINT` command will succeed.

I will create a SQL file `doc/sql/fix_device_fk_data.sql` with queries to identify and fix these issues.

## 3. Verify Code
The code I previously wrote (`device_manage_service.go`) already checks for the existence of `DeviceTypeID` for *new* requests, so once the DB is fixed, the application will maintain data integrity.

I will create the SQL script now.
