function requestShape(overrides) {
  return Object.assign(
    {
      body: {},
      params: {},
      query: {},
      flashes: [],
      flash(category, message) {
        this.flashes.push({ category, message });
      },
    },
    overrides || {}
  );
}

function responseShape() {
  return {
    statusCode: 200,
    body: null,
    headers: {},
    view: null,
    viewData: null,
    status(code) {
      this.statusCode = code;
      return this;
    },
    render(view, data) {
      this.view = view;
      this.viewData = data || null;
      return this;
    },
    redirect(location) {
      this.statusCode = 302;
      this.headers.location = location;
      return this;
    },
    json(body) {
      this.body = body;
      this.headers["content-type"] = "application/json";
      return this;
    },
  };
}

function invoke(handler, request) {
  const response = responseShape();
  handler(requestShape(request), response);
  return response;
}

module.exports = { invoke, requestShape, responseShape };
