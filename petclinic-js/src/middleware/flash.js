/**
 * Mirrors Spring MVC's RedirectAttributes.addFlashAttribute(), which under the
 * hood uses the default SessionFlashMapManager: a flash message set before a
 * redirect is stored server-side and consumed by exactly the next request.
 * (This is the one legitimate use of a session in the Java app - Spring MVC
 * creates one implicitly for this purpose even with no spring-security on the
 * classpath. CSRF has no such equivalent and was removed.)
 */
function flashMiddleware(req, res, next) {
  req.session.flashMessages = req.session.flashMessages || [];

  req.flash = (category, message) => {
    req.session.flashMessages.push({ category, message });
  };

  Object.defineProperty(res.locals, "flashMessages", {
    configurable: true,
    get() {
      const msgs = req.session.flashMessages || [];
      req.session.flashMessages = [];
      return msgs;
    },
  });

  next();
}

module.exports = { flashMiddleware };
