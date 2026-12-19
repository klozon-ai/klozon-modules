function run({ params }) {
  return { slug: params.slug, title: params.title.trim(), summary: params.summary.trim() };
}
