# Changelog

This file documents the changes applied to align product models, repositories, handlers, services, and UI with the `products` table schema from `internal/database/migrations/002_products.sql`.

## Summary
- Replaced legacy todo-style product fields (`title`, `priority`, `status`, `due_date`, `completed_at`) with product catalog fields (`name`, `slug`, `material`, `origin`, `care_notes`, `sort_order`, `is_active`, `is_featured`, `category_id`).
- Updated repository SQL to insert/query/update by the new schema columns.
- Updated HTTP handlers to parse and validate new fields from forms.
- Updated service logs to use `name`/`slug`.
- Updated UI templates and generated files to display/edit the new product fields.
- Added support for `products.images` stored as `JSONB` and exposed via DTOs, model, handlers, and UI forms.

## Detailed Changes

### `internal/model/product/dto.go`
- `CreateProductPayload`:
  - Removed: `Title`, `Priority`, `DueDate`.
  - Added: `CategoryID`, `Name`, `Slug`, `Material`, `Origin`, `CareNotes`, `SortOrder`, `IsActive`, `IsFeatured`.
  - Expanded validation and max lengths to align with product descriptions/care notes.
  - Added: `Images` as `json.RawMessage`.
- `UpdateProductPayload`:
  - Removed: `Title`, `Status`, `Priority`.
  - Added: `CategoryID`, `Name`, `Slug`, `Material`, `Origin`, `CareNotes`, `SortOrder`, `IsActive`, `IsFeatured`.
  - Added: `Images` as `json.RawMessage`.
- `GetProductsQuery`:
  - Removed: `Status`, `Priority`, `Overdue`, `Completed`.
  - Added: `CategoryID`, `IsActive`, `IsFeatured`.
  - Sort whitelist updated to `created_at`, `updated_at`, `name`, `slug`, `sort_order`, `is_active`, `is_featured`.

### `internal/model/product/product.go`
- Removed todo-oriented types and helpers:
  - `Status`, `Priority`, `ProductStats`, `UserWeeklyStats`, `IsOverdue`.
- `Product` struct now matches schema:
  - Added: `CategoryID`, `Name`, `Slug`, `Material`, `Origin`, `CareNotes`, `IsActive`, `IsFeatured`.
  - Added: `Images` as `json.RawMessage` mapped to `images`.
  - Removed: `Title`, `Status`, `Priority`, `DueDate`, `CompletedAt`.

### `internal/repository/product.go`
- `CreateProduct`:
  - Insert columns replaced with schema fields.
  - Defaults applied in repo for `sort_order`, `is_active`, `is_featured` if payload omits.
  - Added `images` binding with default `[]`.
  - Error messages now reference `name` instead of `title`.
- `GetProducts`:
  - Filters updated to `category_id`, `is_active`, `is_featured`.
  - Search now matches `name`, `slug`, `description`, `material`, `origin`.
  - Sort whitelist updated to match schema columns.
  - Order handling now supports explicit `asc` or `desc`.
- `UpdateProduct`:
  - Set clauses updated to schema fields.
  - Removed status/priority/completed-at logic.
  - Added support for updating `images`.
  - Now always updates `updated_at`.
- `GetProductByID`:
  - Removed unnecessary `GROUP BY`.

### `internal/handler/product.go`
- View mapping:
  - `ProductView` now receives `Name`, `Slug`, `Material`, `Origin`, `CareNotes`, `SortOrder`, `CategoryID`, `IsActive`, `IsFeatured`.
- Create form handling:
  - Reads `name`, `slug`, `description`, `material`, `origin`, `careNotes`, `images`, `sortOrder`, `categoryId`, `isActive`, `isFeatured`.
  - Validates required `name` and `slug`.
  - Parses `sortOrder` (non-negative) and boolean fields.
  - Parses optional `categoryId` UUID.
- Update form handling:
  - Mirrors create parsing/validation but with optional updates.
- Added helpers:
  - `parseBoolString` to parse `true`/`false` strings.
  - `parsePositiveInt` to parse non-negative integers.
  - `parseJSONRaw` to validate JSON payloads.
- Imports updated to include `strconv`.

### `internal/service/product.go`
- Log fields updated:
  - `title` -> `name`, removed `priority`/`status`.
  - Logs now include `name` and `slug`.

### UI Templates (source)
- `ui/pages/home.templ`:
  - `ProductView` updated to include new fields.
  - Priority/status badges replaced with featured/active indicators.
  - Display now shows `Name` and `Slug`.
- `ui/pages/create.templ`:
  - Form fields now match schema (name, slug, description, material, origin, careNotes, sortOrder, categoryId, isActive, isFeatured).
  - Added `Images (JSON)` textarea.
- `ui/pages/update.templ`:
  - Form fields updated to match schema.
  - Added `Images (JSON)` textarea.
  - Added `fmt` import for sort order formatting.

### UI Templates (generated)
- `ui/pages/home_templ.go`:
  - Regenerated content manually to align with `home.templ`.
- `ui/pages/create_templ.go`:
  - Regenerated content manually to align with `create.templ`.
- `ui/pages/update_templ.go`:
  - Regenerated content manually to align with `update.templ`.
  - Uses `strconv.Itoa` for sort order.
  - Updated select options for `isActive` and `isFeatured`.
  - Added support for `Images (JSON)` textarea output.

## Notes
- `gofmt` was not available in the environment, so auto-formatting could not be run.
- Generated templ files were updated directly to keep runtime output aligned with template changes.
