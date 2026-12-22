.PHONY: check e2e

check:
	$(MAKE) -C be check
	cd fe && npm run check

e2e:
	cd fe && npm run e2e
