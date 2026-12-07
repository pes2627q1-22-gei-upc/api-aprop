CREATE TABLE "public"."xp_gains" (
  "id"      bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  "userid"  uuid    NOT NULL,
  "action"  text    NOT NULL,
  "date"    date    NOT NULL DEFAULT CURRENT_DATE,
  "points"  integer NOT NULL,
  "entity_id" integer,
  CONSTRAINT "xp_gains_action_check" CHECK (btrim(action) <> ''),
  CONSTRAINT "xp_gains_points_check" CHECK (points > 0),
  CONSTRAINT "xp_gains_pkey" PRIMARY KEY (id),
  CONSTRAINT "xp_gains_userid_fkey" FOREIGN KEY (userid) REFERENCES public.users(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX "xp_gains_user_action_date_key" ON "public"."xp_gains" (userid, action, date) WHERE entity_id IS NULL;
CREATE UNIQUE INDEX "xp_gains_user_action_entity_key" ON "public"."xp_gains" (userid, action, entity_id) WHERE entity_id IS NOT NULL;
CREATE UNIQUE INDEX "xp_gains_interest_test_once_key" ON "public"."xp_gains" (userid, action) WHERE action = 'interest_test_completed' AND entity_id IS NULL;

CREATE INDEX "xp_gains_user_date_idx" ON "public"."xp_gains" (userid, date DESC, id DESC);

ALTER TABLE "public"."xp_gains" ENABLE ROW LEVEL SECURITY;

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."xp_gains" TO "anon", "authenticated";
GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."xp_gains" TO "service_role";
REVOKE ALL ON TABLE "public"."xp_gains" FROM "postgres";
GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."xp_gains" TO "postgres";
REVOKE ALL ON SEQUENCE "public"."xp_gains_id_seq" FROM "anon";
GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."xp_gains_id_seq" TO "anon";
REVOKE ALL ON SEQUENCE "public"."xp_gains_id_seq" FROM "authenticated";
GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."xp_gains_id_seq" TO "authenticated";
REVOKE ALL ON SEQUENCE "public"."xp_gains_id_seq" FROM "postgres";
GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."xp_gains_id_seq" TO "postgres";
REVOKE ALL ON SEQUENCE "public"."xp_gains_id_seq" FROM "service_role";
GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."xp_gains_id_seq" TO "service_role";
