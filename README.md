<header id="readme-top">
  <div align="center">
    <h1>CourseEnrollment*</h1>
    <p><i>*The name is used solely as a project identifier. Any resemblance to existing names, trademarks, brands, or copyrighted works is unintentional. All rights remain with their respective owners.</i></p>
    <p>A full-stack course planning and enrollment application built with Go, Gin, Nuxt, MySQL, and Redis.</p>
    <p>
      CourseEnrollment models academic course catalogs, student course-plan baskets, credit limit enforcement, and admin review workflows with JWT authentication and AES-256-GCM encrypted API IDs.
    </p>
    <a href="#installation">Installation</a>
    &middot;
    <a href="#commands">Commands</a>
    &middot;
    <a href="#demo">Demo</a>
    &middot;
    <a href="#api">API</a>
    &middot;
    <a href="#testing">Testing</a>
    <br><br>
    <img src="https://img.shields.io/badge/Nuxt-00DC82?style=for-the-badge&logo=nuxt&logoColor=white" alt="Nuxt Badge" />
    <img src="https://img.shields.io/badge/Tailwind_CSS-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white" alt="Tailwind CSS Badge" />
    <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Badge" />
    <img src="https://img.shields.io/badge/Gin-000000?style=for-the-badge&logo=gin&logoColor=white" alt="Gin Badge" />
    <img src="https://img.shields.io/badge/MySQL-4479A1?style=for-the-badge&logo=mysql&logoColor=white" alt="MySQL Badge" />
    <img src="https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white" alt="Redis Badge" />
    <img src="https://img.shields.io/badge/JWT-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white" alt="JWT Badge" />
  </div>
</header>

<hr>

<details>
  <summary>Table of Contents</summary>
  <ol>
    <li><a href="#overview">Overview</a></li>
    <li><a href="#roles">Roles</a></li>
    <li><a href="#features">Features</a></li>
    <li><a href="#structure">Structure</a></li>
    <li><a href="#prerequisites">Prerequisites</a></li>
    <li><a href="#installation">Installation</a></li>
    <li><a href="#configuration">Configuration</a></li>
    <li><a href="#usage">Usage</a></li>
    <li><a href="#commands">Commands</a></li>
    <li><a href="#demo">Demo</a></li>
    <li><a href="#api">API</a></li>
    <li><a href="#testing">Testing</a></li>
    <li><a href="#license">License</a></li>
  </ol>
</details>

<section id="overview">
  <header>
    <h2>Overview</h2>
  </header>
  <p>
    CourseEnrollment is a monorepo project combining a Go REST API (<code>endpoint/</code>) and a Nuxt 4 frontend (<code>frontend/</code>) backed by MySQL (v3 schema) and Redis caching.
  </p>
  <p>
    Students browse available courses, add them to a draft course plan within their credit limit, submit plans for approval, and track item-level decisions. Administrators manage the course catalog, student accounts, and course plan reviews.
  </p>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="roles">
  <header>
    <h2>Roles</h2>
  </header>
  <ul>
    <li><strong>Admin</strong>: manages courses and student records, reviews submitted course plans, and approves or rejects plans in bulk or per course item.</li>
    <li><strong>Student</strong>: browses the course catalog, adds or removes courses in a draft basket (subject to <code>max_credits</code>), submits plans, cancels non-approved plans, and views approval status history.</li>
  </ul>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="features">
  <header>
    <h2>Features</h2>
  </header>
  <ul>
    <li>Separate <code>admins</code> and <code>students</code> tables (v3 schema) with ULIDs and soft deletes.</li>
    <li>JWT authentication with role-based access control (<code>ADMIN</code> and <code>STUDENT</code>).</li>
    <li>AES-256-GCM encrypted resource IDs (random nonces, scope-bound AAD, URL-safe Base64) across API requests, responses, and frontend routes.</li>
    <li>Redis read-through caching with automatic prefix invalidation on mutations.</li>
    <li>IP-based rate limiting and multi-language backend responses (<code>en</code>, <code>id</code>, <code>ja</code> via <code>Accept-Language</code>).</li>
    <li>Zod schema validation and entity mappers on the Nuxt frontend, plus search and 15-per-page pagination on student and course lists.</li>
  </ul>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<a id="structure"></a>

## Structure

<pre><code>CourseEnrollment/
├── database/
│   ├── course_enrollment_v3.mwb  # MySQL Workbench model (v3)
│   ├── course_enrollment_v3.sql  # MySQL v3 schema DDL
│   ├── dummy_v3.sql              # Sample seed data for courses, admins, students
│   └── erd_v3.png                # Entity Relationship Diagram (v3)
├── docs/                         # Demo screenshots
├── endpoint/                     # Go (Gin + GORM) REST API
│   ├── config/                   # MySQL and Redis client setup
│   ├── constants/                # Role and status enums
│   ├── controllers/              # HTTP handlers
│   ├── dto/
│   │   ├── request/              # Request binding structs
│   │   └── response/             # Encrypted-ID response DTO mappers
│   ├── i18n/                     # Nested locale loader and translator
│   ├── locales/                  # en.json, id.json, ja.json
│   ├── middleware/               # JWT, role guard, and rate limiter
│   ├── models/                   # GORM models and ULID BeforeCreate hooks
│   ├── repositories/             # Data access and Redis caching
│   ├── routes/                   # Gin router and CORS configuration
│   ├── utils/
│   │   ├── helpers/              # Request parsing, language, and ULID helpers
│   │   ├── idcipher/             # AES-256-GCM ID encryption/decryption
│   │   └── token/                # JWT generation and validation
│   ├── .env.example              # Backend environment template
│   ├── go.mod
│   └── main.go
├── frontend/                     # Nuxt 4 + Tailwind CSS + Zod web app
│   ├── app/
│   │   ├── components/           # Modal, SearchBar, PaginationControls, error views
│   │   ├── composables/          # Search & pagination state helper
│   │   ├── constants/            # Role and status enums
│   │   ├── dto/                  # Zod validation schemas
│   │   ├── mapper/               # DTO-to-model and status badge mappers
│   │   ├── middleware/           # auth, guest, admin, and student route guards
│   │   ├── models/               # TypeScript domain interfaces
│   │   ├── pages/                # Auth, admin, and student views
│   │   ├── plugins/              # $api fetch client
│   │   ├── services/             # Typed API service wrappers
│   │   ├── types/                # Shared auth types
│   │   └── utils/                # JWT helpers and date formatting
│   ├── public/                   # Static assets
│   ├── nuxt.config.ts
│   └── package.json
├── LICENSE
└── README.md</code></pre>

<p align="right"><a href="#readme-top">Back to top</a></p>

<br>

<section id="prerequisites">
  <header>
    <h2>Prerequisites</h2>
  </header>
  <table>
    <thead>
      <tr>
        <th>Component</th>
        <th>Requirements</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td><strong>Backend API</strong></td>
        <td>
          <ul>
            <li>Go 1.25 or newer</li>
            <li>MySQL 8.x</li>
            <li>Redis 7.x</li>
          </ul>
        </td>
      </tr>
      <tr>
        <td><strong>Frontend</strong></td>
        <td>
          <ul>
            <li>Node.js 20 or newer</li>
            <li>npm</li>
          </ul>
        </td>
      </tr>
    </tbody>
  </table>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<a id="installation"></a>

## Installation

1. Clone the repository.

```sh
git clone https://github.com/Yosimaril/CourseEnrollment.git
cd CourseEnrollment
```

2. Create the MySQL database and import the v3 schema (and optional sample data).

```sh
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS course_enrollment DEFAULT CHARACTER SET utf8mb4;"
mysql -u root -p course_enrollment < database/course_enrollment_v3.sql
mysql -u root -p course_enrollment < database/dummy_v3.sql
```

3. Configure and start the Go backend API (`http://localhost:8000`).

```sh
cd endpoint
cp .env.example .env
# Edit .env with your MySQL/Redis credentials, JWT_SECRET, and a 64-char hex ID_ENCRYPTION_KEY
go mod tidy
go run main.go
```

4. In a second terminal, configure and start the Nuxt frontend (`http://localhost:3000`).

```sh
cd frontend
npm install
echo NUXT_PUBLIC_API_URL=http://localhost:8000 > .env
npm run dev
```

<p align="right"><a href="#readme-top">Back to top</a></p>

<br>

<section id="configuration">
  <header>
    <h2>Configuration</h2>
  </header>
  <p>
    Backend settings are loaded from <code>endpoint/.env</code> (see <code>endpoint/.env.example</code>):
  </p>
  <ul>
    <li><code>DB_HOST</code>, <code>DB_PORT</code>, <code>DB_NAME</code>, <code>DB_USER</code>, <code>DB_PASS</code> — MySQL connection details (default database name: <code>course_enrollment</code>).</li>
    <li><code>REDIS_HOST</code>, <code>REDIS_PORT</code>, <code>REDIS_DB</code>, <code>REDIS_PASS</code> — Redis connection details.</li>
    <li><code>JWT_SECRET</code> — HMAC-SHA256 secret used to sign JWT tokens.</li>
    <li><code>ID_ENCRYPTION_KEY</code> — Required 64-character hex string (32 bytes) for AES-256-GCM resource ID encryption. Never expose this to the frontend.</li>
    <li><code>RATE_LIMIT</code>, <code>CACHE_TTL</code> — Rate-limiter and cache configuration values.</li>
  </ul>
  <p>
    Frontend runtime settings are loaded from <code>frontend/.env</code>:
  </p>
  <ul>
    <li><code>NUXT_PUBLIC_API_URL</code> — Base URL of the Go API (<code>http://localhost:8000</code> for local development).</li>
  </ul>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="usage">
  <header>
    <h2>Usage</h2>
  </header>
  <ul>
    <li>Open <code>http://localhost:3000</code> and register a new account or sign in.</li>
    <li><strong>Students</strong> can browse and search courses, add courses to their basket, submit a course plan, and track or cancel pending requests.</li>
    <li><strong>Admins</strong> can manage courses and student accounts, search/paginate records, and approve or reject submitted course plans.</li>
  </ul>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="commands">
  <header>
    <h2>Commands</h2>
  </header>
  <table>
    <thead>
      <tr>
        <th>Command</th>
        <th>Directory</th>
        <th>Description</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td><code>go run main.go</code></td>
        <td><code>endpoint/</code></td>
        <td>Start the Go REST API server on port <code>8000</code>.</td>
      </tr>
      <tr>
        <td><code>go build ./...</code></td>
        <td><code>endpoint/</code></td>
        <td>Compile all backend Go packages.</td>
      </tr>
      <tr>
        <td><code>go vet ./...</code></td>
        <td><code>endpoint/</code></td>
        <td>Run Go static analysis checks.</td>
      </tr>
      <tr>
        <td><code>go test ./...</code></td>
        <td><code>endpoint/</code></td>
        <td>Run backend Go tests.</td>
      </tr>
      <tr>
        <td><code>npm install</code></td>
        <td><code>frontend/</code></td>
        <td>Install Nuxt frontend dependencies.</td>
      </tr>
      <tr>
        <td><code>npm run dev</code></td>
        <td><code>frontend/</code></td>
        <td>Run the Nuxt development server on port <code>3000</code>.</td>
      </tr>
      <tr>
        <td><code>npm run build</code></td>
        <td><code>frontend/</code></td>
        <td>Build the Nuxt application for production.</td>
      </tr>
    </tbody>
  </table>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="demo">
  <header>
    <h2>Demo</h2>
  </header>

  <p align="center">
    <img src="docs/photo_1.png" width="300" alt="Dashboard Page">
  </p>
  <p align="center">Admin and student dashboard overview</p>

  <br>

  <p align="center">
    <img src="docs/photo_2.png" width="300" alt="Course List Page">
  </p>
  <p align="center">Course list and course browsing</p>

  <br>

  <p align="center">
    <img src="docs/photo_3.png" width="300" alt="Course Plan Page">
  </p>
  <p align="center">Student course plan draft</p>

  <br>

  <p align="center">
    <img src="docs/photo_4.png" width="300" alt="Approval Page">
  </p>
  <p align="center">Admin review and approval</p>

  <br>

  <p align="center">
    <img src="docs/photo_5.png" width="300" alt="Approval Detail Page">
  </p>
  <p align="center">Approval detail view</p>

  <br>

  <p align="center">
    <img src="docs/photo_6.png" width="300" alt="History Page">
  </p>
  <p align="center">Student course plan history</p>

  <br>

  <p align="center">
    <img src="docs/photo_7.png" width="300" alt="Profile Page">
  </p>
  <p align="center">Additional project screen</p>

  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="api">
  <header>
    <h2>API</h2>
  </header>
  <p>
    Base URL: <code>http://localhost:8000</code>. Protected routes require a Bearer JWT in the <code>Authorization</code> header. Resource identifiers (<code>:id</code>, <code>:course_id</code>, <code>:course_plan_id</code>, and ID fields in JSON payloads/responses) are AES-256-GCM encrypted URL-safe strings.
  </p>

  <table>
    <thead>
      <tr>
        <th>Endpoint</th>
        <th>Method</th>
        <th>Auth</th>
        <th>Role</th>
        <th>Description</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td><code>/auth/login</code></td>
        <td>POST</td>
        <td>No</td>
        <td>Public</td>
        <td>Authenticate admin or student by email and password and return a JWT token.</td>
      </tr>
      <tr>
        <td><code>/auth/register</code></td>
        <td>POST</td>
        <td>No</td>
        <td>Public</td>
        <td>Register a new <code>STUDENT</code> (with NRP) or <code>ADMIN</code> account and return a JWT token.</td>
      </tr>
      <tr>
        <td><code>/courses</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>List courses (supports optional <code>?name=</code> filter).</td>
      </tr>
      <tr>
        <td><code>/courses/:id</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Retrieve a single course by encrypted ID.</td>
      </tr>
      <tr>
        <td><code>/course-plans</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>List course plans (supports <code>?student_id=</code> and <code>?status=</code>).</td>
      </tr>
      <tr>
        <td><code>/course-plans/:id</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Retrieve a course plan by encrypted ID.</td>
      </tr>
      <tr>
        <td><code>/course-plans</code></td>
        <td>POST</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Create a course plan.</td>
      </tr>
      <tr>
        <td><code>/course-plans/:id</code></td>
        <td>PUT</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Update a course plan.</td>
      </tr>
      <tr>
        <td><code>/course-plans/:id</code></td>
        <td>DELETE</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Soft-delete a course plan.</td>
      </tr>
      <tr>
        <td><code>/course-plan-items</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>List course plan items (supports <code>?course_plan_id=</code> and <code>?course_id=</code>).</td>
      </tr>
      <tr>
        <td><code>/course-plan-items/:course_plan_id/:course_id</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Retrieve a course plan item by composite encrypted IDs.</td>
      </tr>
      <tr>
        <td><code>/course-plan-items</code></td>
        <td>POST</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Create a course plan item (enforces student <code>max_credits</code>).</td>
      </tr>
      <tr>
        <td><code>/course-plan-items/:course_plan_id/:course_id</code></td>
        <td>PUT</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Update a course plan item status or remarks.</td>
      </tr>
      <tr>
        <td><code>/course-plan-items/:course_plan_id/:course_id</code></td>
        <td>DELETE</td>
        <td>Yes</td>
        <td>Authenticated</td>
        <td>Soft-delete a course plan item.</td>
      </tr>
      <tr>
        <td><code>/student/course-plan</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Student only</td>
        <td>Retrieve the authenticated student's current draft course plan.</td>
      </tr>
      <tr>
        <td><code>/student/course-plans</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Student only</td>
        <td>Retrieve the authenticated student's course plan history.</td>
      </tr>
      <tr>
        <td><code>/student/course-plan/submit</code></td>
        <td>POST</td>
        <td>Yes</td>
        <td>Student only</td>
        <td>Submit the authenticated student's current draft course plan for review.</td>
      </tr>
      <tr>
        <td><code>/student/course-plans/:id</code></td>
        <td>DELETE</td>
        <td>Yes</td>
        <td>Student only</td>
        <td>Cancel a non-approved course plan owned by the authenticated student.</td>
      </tr>
      <tr>
        <td><code>/student/picked-courses</code></td>
        <td>POST</td>
        <td>Yes</td>
        <td>Student only</td>
        <td>Add a course to the authenticated student's draft basket.</td>
      </tr>
      <tr>
        <td><code>/student/picked-courses/:course_id</code></td>
        <td>DELETE</td>
        <td>Yes</td>
        <td>Student only</td>
        <td>Remove a course from the authenticated student's draft basket.</td>
      </tr>
      <tr>
        <td><code>/admin/admins</code></td>
        <td>GET / POST</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>List or create admin accounts.</td>
      </tr>
      <tr>
        <td><code>/admin/admins/:id</code></td>
        <td>GET / PUT / DELETE</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>Retrieve, update, or soft-delete an admin account.</td>
      </tr>
      <tr>
        <td><code>/admin/students</code></td>
        <td>GET / POST</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>List or create student accounts.</td>
      </tr>
      <tr>
        <td><code>/admin/students/:id</code></td>
        <td>GET / PUT / DELETE</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>Retrieve, update, or soft-delete a student account.</td>
      </tr>
      <tr>
        <td><code>/admin/courses</code></td>
        <td>GET / POST</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>List or create courses.</td>
      </tr>
      <tr>
        <td><code>/admin/courses/:id</code></td>
        <td>GET / PUT / DELETE</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>Retrieve, update, or soft-delete a course.</td>
      </tr>
      <tr>
        <td><code>/admin/course-plans</code></td>
        <td>GET</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>List course plans for admin review (supports <code>?status=PENDING_REVIEW</code>).</td>
      </tr>
      <tr>
        <td><code>/admin/course-plans/:id/review</code></td>
        <td>PUT</td>
        <td>Yes</td>
        <td>Admin only</td>
        <td>Approve or reject all or selected course items in a submitted course plan.</td>
      </tr>
    </tbody>
  </table>

  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="testing">
  <header>
    <h2>Testing</h2>
  </header>
  <p>Run backend checks and tests from <code>endpoint/</code>:</p>
  <pre><code>go test ./...
go vet ./...
go build ./...</code></pre>
  <p>Verify the Nuxt frontend production build from <code>frontend/</code>:</p>
  <pre><code>npm run build</code></pre>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>

<br>

<section id="license">
  <header>
    <h2>License</h2>
  </header>
  <p>Distributed under the MIT License. See <a href="LICENSE"><code>LICENSE</code></a> for more information.</p>
  <p align="right"><a href="#readme-top">Back to top</a></p>
</section>
