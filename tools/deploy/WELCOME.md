
  SODAX SCAN · PRODUCTION
  =======================

  This machine hosts the live sodaxscan.com stack:
  nginx (TLS) -> scan (Go server, pages + /api) and the indexer.

  Type  deploy  to pull updates, rebuild, restart and smoke test.

    deploy            menu
    deploy all        pull + rebuild everything
    deploy scan       frontend/API only
    deploy indexer    indexer only
    deploy smoke      check the site and indexer are healthy
    deploy logs scan  follow logs (scan | indexer | nginx)

  Repo:    /home/ec2-user/xcallscan-v3
  Config:  server/.env (DB, ADMIN_SECRET), indexer/.env
  The DB is the live relayer database. Be careful with anything that writes.

