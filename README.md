# KM Dashboard

A public page for your home server: live charts, date, uptime, your links with a green or red status, and widgets you choose. A separate, private admin page changes everything on it, with a live preview.

![Public page](docs/public.png)
![Admin page](docs/admin.png)

## Two ports

| Port | What it is | Who should reach it |
| --- | --- | --- |
| `8811` | Public page, read-only | Anyone. Forward or tunnel **only this one** |
| `8812` | Admin page, password protected | Only your home network |

Both numbers can be changed in the Docker settings (the left side of `ports`).

## Install

**LapiOS:** App store → KM Dashboard.

**Docker Compose:** download [docker-compose.yml](docker-compose.yml), then

```bash
KMD_ADMIN_PASSWORD='a long password' docker compose up -d
```

Without a password one is generated and written to the log (`docker logs kmdashboard`).

## What you can change on the admin page

- **Links:** name, address, description, icon or image, color, group, order, hidden, status check
- **Widgets:** CPU load, CPU temperature, memory, storage, clock, uptime, services, weather, countdown, text, image, embedded page. Any number, order, width, title and color
- **Appearance:** ready-made looks, all colors for the light and dark theme, font, card style, rounding, background image, layout, your own CSS
- **Page:** title, introduction, logo, footer, language (English, Hungarian), search engines
- **Backup:** download and load the settings

Visitors see nothing until you press **Publish**. Pages that are already open update by themselves.

## Links in the Docker settings

Links can also be given as environment variables: `KMD_LINKS` (several, separated by `;`) or `KMD_LINK_1`, `KMD_LINK_2` and so on.

```
KMD_LINK_1=Jellyfin|https://movies.example.com|Movies and series|icon=🎬|check=http://192.168.0.10:8096
KMD_LINK_2=Blog|https://blog.example.com
```

Only the address is required. `check=` is the address the server tests when it differs from the public one (`tcp://host:port` also works), and `check=off` turns the test off. A change here is applied at the next start; what you edited or deleted on the admin page is not undone.

| Variable | Meaning |
| --- | --- |
| `KMD_ADMIN_PASSWORD` | Admin password, at least 8 characters |
| `KMD_LINKS`, `KMD_LINK_<n>` | Links |
| `KMD_TITLE`, `KMD_LANG` | Title and language (`auto`, `en`, `hu`) at the first start |
| `KMD_ADMIN_REMOTE` | `true`: the admin page also answers through a proxy. Use it only behind HTTPS |

## What visitors can and cannot see

The public page shows percentages, the temperature, the uptime and what you write on it. It **never** contains the host name, IP addresses, operating system, hardware model, running programs or containers, the addresses used for checking, or the reason of a failure. A value whose widget is not on the page is not sent either. A link to a home network address appears with its name and status, but without the address. The uptime does tell when the server was last restarted; remove the widget if you do not want that.

The container needs no host folder, no Docker socket and no privileges. It runs as a normal user on a read-only file system and contains a single program. The public port accepts no changes at all; the admin port refuses internet addresses and requests that come through a proxy or tunnel, and limits failed sign-ins.

## More disks

The storage widget shows the disk of Docker. For another drive, mount an **empty folder** of it: `- /mnt/data/empty:/disks/Data:ro`. The files on the drive stay invisible to the container.

## Good to know

- Temperature needs a sensor that Linux knows. Virtual machines and Docker Desktop usually have none.
- The weather comes from [Open-Meteo](https://open-meteo.com), only if you add that widget. The server fetches it, not the visitor.
- A link is down after two failed attempts. HTTP 401, 403, 405 and 429 count as available, because the service answers.

## Development

```bash
docker build -t kmdashboard .   # also runs the tests
```

Go standard library and plain JavaScript, no dependencies. MIT license. Font: [Hanken Grotesk](https://github.com/marcologous/hanken-grotesk) (SIL Open Font License).
