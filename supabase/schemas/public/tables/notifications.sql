-- Several notifications of the same user may share notificationdate (Taiga #349).
-- The primary key is id. There is no alt_key and no UNIQUE (userid, notificationdate):
-- migration 000006 replaced the old primary key, and 000031 dropped alt_key.
CREATE TABLE "public"."notifications" (
  "id"               integer                     GENERATED ALWAYS AS IDENTITY NOT NULL,
  "userid"           uuid                        NOT NULL,
  "notificationdate" timestamp without time zone NOT NULL,
  "friend"           uuid,
  "requestdate"      timestamp without time zone,
  "event"            integer,
  "type"             integer                     NOT NULL,
  "read"             boolean                     NOT NULL DEFAULT false,
  "text"             character varying           NOT NULL,
  "pushedat"         timestamp without time zone,
  CONSTRAINT "notifications_check" CHECK ((userid <> friend)),
  CONSTRAINT "notifications_event_fkey" FOREIGN KEY (EVENT) REFERENCES public.events(id),
  CONSTRAINT "notifications_friend_userid_requestdate_fkey" FOREIGN KEY (friend, userid, requestdate) REFERENCES public.friendrequests(sender, receiver, datesent),
  CONSTRAINT "notifications_pkey" PRIMARY KEY (id),
  CONSTRAINT "notifications_type_fkey" FOREIGN KEY (TYPE) REFERENCES public.notificationtypes(id),
  CONSTRAINT "userid_fkey" FOREIGN KEY (userid) REFERENCES public.users(id)
);

CREATE INDEX "notifications_pending_push_idx" ON "public"."notifications" (id) WHERE pushedat IS NULL;

ALTER TABLE "public"."notifications"
  ENABLE ROW LEVEL SECURITY;

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."notifications" TO "anon", "authenticated";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."notifications" TO "service_role";

REVOKE ALL ON TABLE "public"."notifications" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."notifications" TO "postgres";

REVOKE ALL ON SEQUENCE "public"."notifications_id_seq" FROM "anon";

GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."notifications_id_seq" TO "anon";

REVOKE ALL ON SEQUENCE "public"."notifications_id_seq" FROM "authenticated";

GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."notifications_id_seq" TO "authenticated";

REVOKE ALL ON SEQUENCE "public"."notifications_id_seq" FROM "postgres";

GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."notifications_id_seq" TO "postgres";

REVOKE ALL ON SEQUENCE "public"."notifications_id_seq" FROM "service_role";

GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."notifications_id_seq" TO "service_role";
