# SQAS Path Purpose Guide

This section explains the purpose of each path and what it stores.

- `/sqas/package`  
	Shared reusable package library used by frontend and other modules. It stores common code such as client, config helpers, crypto, language, logging, models, pagination, utilities, validation, and wrappers.

- `/sqas/frontend/app.go`  
	Frontend application entry point. It stores startup logic: logger setup, database connection lifecycle, webserver boot, and graceful shutdown handling.

- `/sqas/frontend/.storage`  
	Runtime storage folder. It stores generated and temporary artifacts such as logs (`.logs`), keys (`keys`), generated route dumps (`routes/routes.json`), and temporary files (`tmp`).

- `/sqas/frontend/config`  
	Frontend configuration package. It stores config loading/parsing logic (`config.yml` reader), key retrieval helpers, and connection helper functions used by the app.

- `/sqas/frontend/services/usecase`  
	Use-case (business flow) layer for frontend features. It stores service interfaces and implementations that orchestrate feature logic and call backend systems (example: role use case calls library API endpoints).

- `/sqas/frontend/webserver/routes`  
	Global route registration layer. It stores Echo router setup: middleware attachment, static file route registration, validator setup, and delegation to subsystem route groups.

- `/sqas/frontend/webserver/middlewares`  
	HTTP middleware definitions. It stores reusable request/response middleware such as CORS, CSRF, JWT, gzip, logger, secure headers, session, language context, and panic recovery.

- `/sqas/frontend/webserver/public`  
	Public static assets. It stores files served directly by the web server, including AdminLTE assets, images, downloads, favicon, CSS/JS and related frontend resources.

- `/sqas/frontend/webserver/systems`  
	Subsystem modules and server-rendered views. It stores feature-specific MVC-like pieces (controllers, views, route lookup), shared layouts/errors templates, and system initializers (for example, external/internal client initialization).

- `/sqas/frontend/webserver/systems/layouts`  
	Shared base HTML layouts and partial templates. It stores reusable page shells (for example `master.html`) and common UI fragments used across multiple subsystem views.

- `/sqas/frontend/webserver/systems/sqas/controllers`  
	SQAS feature request handlers. It stores controller functions that receive HTTP requests, validate/bind input, call usecase/services, and return rendered pages or redirects/responses.

- `/sqas/frontend/webserver/systems/sqas/views`  
	SQAS feature view templates. It stores subsystem-specific HTML templates rendered by the server for SQAS pages (for example role list/create/edit/show screens).

- `/sqas/frontend/webserver/renderer.go`  
	Template rendering engine setup file. It stores Goview renderer configuration, template root/master layout settings, and custom template helper functions used in HTML views.

- `/sqas/frontend/webserver/webserver.go`  
	Web server bootstrap file. It stores Echo initialization, renderer/error-handler binding, route wiring, cache/system initialization, startup address binding, and route export generation into `.storage/routes/routes.json`.

## Note