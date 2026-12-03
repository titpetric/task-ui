# Modules

A module is a plugin. It sits in the sidebar beside Dashboard and Runs, opens at `/m/<vendor>/<name>`, and its pages are pages of the instance: the same header, the same sidebar, the same theme. The body is the module's, written in PHP and run inside task-ui by an interpreter the binary holds. Nothing loads in an iframe and nothing is fetched from another host.

task-ui finds its modules at startup. Any directory under the modules folder or the workspace root with a `modinfo.php` in it is a module, and that directory is its root. The instance records each one in the `module` table with the name, the title, the icon and the root, and adds a sidebar row for it. A module that waits for a service sets `setSideBarNeeds`: `claude`, or the id of an integration such as `beszel`, and its row stays out until that is configured. [Settings, Sidebar](settings.md#sidebar) shows or hides the row and moves it.

The footer of a module's page prints how long the body took to render.

The modules that ship with the instance live in the binary and arrive in the data folder on first start, so a fresh instance has them without a checkout. A module in a project's checkout is found the same way, so a repository ships one of its own. The Refinement and Meetings modules that once shipped are archived under `task-ui-archive/`.

Writing one is [Modules](../modules.md), beside the development docs.

---

Previous: [Notes](notes.md) · Next: [Projects and jobs](projects.md) · [Contents](../README.md)
