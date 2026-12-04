.PHONY: check e2e

check:
	$(MAKE) -C be check
	cd fe && npm run check

# A placeholder until there is a flow for Playwright to test.
e2e:
	@echo "e2e: not set up yet"
