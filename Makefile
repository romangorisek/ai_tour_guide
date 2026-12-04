.PHONY: check e2e

# Formatting, vet/staticcheck, type checking and unit tests for be/ and fe/.
check:
	$(MAKE) -C be check
	cd fe && npm run check

# The Playwright flows. Set up in a later ticket, once there is a flow to test.
e2e:
	@echo "e2e: not set up yet"
