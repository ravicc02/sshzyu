-- Admin direct opening records a zero-fee 'open' fund row for audit.
ALTER TABLE reseller_funds DROP CONSTRAINT IF EXISTS reseller_funds_amount_check;
ALTER TABLE reseller_funds ADD CONSTRAINT reseller_funds_amount_check CHECK (amount >= 0);
