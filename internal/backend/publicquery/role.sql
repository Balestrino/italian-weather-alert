SET LOCAL search_path = pg_catalog, public;
SET LOCAL password_encryption = 'scram-sha-256';
DO $provision$
BEGIN
 IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='iwa_public') THEN
   CREATE ROLE iwa_public NOINHERIT;
   COMMENT ON ROLE iwa_public IS 'IWA managed public reader';
 ELSIF NOT EXISTS (
   SELECT FROM pg_roles r WHERE rolname='iwa_public'
   AND shobj_description(r.oid,'pg_authid')='IWA managed public reader'
   AND NOT (rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls)
   AND NOT EXISTS (SELECT FROM pg_auth_members WHERE member=r.oid OR roleid=r.oid)
 ) THEN
   RAISE EXCEPTION 'Unexpected existing public database role';
 END IF;
 EXECUTE format('ALTER ROLE iwa_public LOGIN NOINHERIT PASSWORD %L',
                current_setting('iwa.reader_password'));
END
$provision$;

GRANT USAGE ON SCHEMA public TO iwa_public;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM iwa_public;
GRANT SELECT ON
 acquisition_checks, act_albo_records, act_clarifications, act_references, act_resolutions,
 classification_results, development_publication_current_municipalities,
 development_publication_municipalities, domain_interpretation_events, domain_local_measures,
 domain_measure_bindings, domain_measure_updates, domain_operational_phases,
 domain_preceding_state_warnings, domain_provenance_events, domain_regional_facts,
 domain_regional_projections, domain_regional_records, domain_temporal_values,
 domain_verification_dependencies, domain_verification_projections, domain_verification_receipts, extracted_measures,
 extraction_evidence, extraction_results, geography_dataset_selections, geography_datasets,
 geography_municipalities, geography_postal_mappings, geography_zone_mappings,
 interpretation_input_equivalences, interpretation_reuse, processing_runs,
 registry_acceptance_reviews, registry_authorities, registry_channels,
 registry_configurations, registry_events, registry_interpretation_suspensions,
 registry_products, registry_public_sources, registry_regressions, registry_sources,
 retained_acquisitions, retained_documents, retained_objects, retained_resources, retained_versions,
 territorial_current_sources, territorial_dataset_regions, territorial_regions,
 territorial_source_associations
 TO iwa_public;
GRANT SELECT, INSERT, DELETE ON public_query_views TO iwa_public;
